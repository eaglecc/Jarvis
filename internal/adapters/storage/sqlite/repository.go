package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"jarvis/internal/domain"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type Repository struct {
	db   *sql.DB
	path string
	mu   sync.Mutex
}

func OpenDefault() (*Repository, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("resolve local app data directory: %w", err)
	}
	dataDir := filepath.Join(cacheDir, "Jarvis", "data")
	if override := strings.TrimSpace(os.Getenv("JARVIS_DATA_DIR")); override != "" {
		dataDir = override
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create Jarvis data directory: %w", err)
	}
	return Open(filepath.Join(dataDir, "jarvis.db"))
}

func Open(path string) (*Repository, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	dsn := "file:" + filepath.ToSlash(path) +
		"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open SQLite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	repository := &Repository{db: db, path: path}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping SQLite: %w", err)
	}
	if err := repository.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return repository, nil
}

func (r *Repository) Initialize(ctx context.Context) (domain.Conversation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := nowString()
	if _, err := r.db.ExecContext(
		ctx,
		`INSERT OR IGNORE INTO conversations
			(id, title, is_default, created_at, updated_at)
			VALUES (?, ?, 1, ?, ?)`,
		domain.DefaultConversationID,
		"Jarvis",
		now,
		now,
	); err != nil {
		return domain.Conversation{}, fmt.Errorf("ensure default conversation: %w", err)
	}

	if _, err := r.db.ExecContext(
		ctx,
		`UPDATE messages
		 SET status = 'interrupted', error_code = 'interrupted', updated_at = ?
		 WHERE status = 'streaming'`,
		now,
	); err != nil {
		return domain.Conversation{}, fmt.Errorf("repair interrupted messages: %w", err)
	}

	var conversation domain.Conversation
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, title, created_at, updated_at
		 FROM conversations WHERE is_default = 1 LIMIT 1`,
	).Scan(
		&conversation.ID,
		&conversation.Title,
		&conversation.CreatedAt,
		&conversation.UpdatedAt,
	)
	if err != nil {
		return domain.Conversation{}, fmt.Errorf("load default conversation: %w", err)
	}
	return conversation, nil
}

func (r *Repository) StartTurn(
	ctx context.Context,
	conversationID string,
	user domain.Message,
	assistant domain.Message,
) (domain.Message, domain.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Message{}, domain.Message{}, fmt.Errorf("begin turn: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var maxSequence sql.NullInt64
	if err := tx.QueryRowContext(
		ctx,
		`SELECT MAX(sequence) FROM messages WHERE conversation_id = ?`,
		conversationID,
	).Scan(&maxSequence); err != nil {
		return domain.Message{}, domain.Message{}, fmt.Errorf("read message sequence: %w", err)
	}

	user.Sequence = maxSequence.Int64 + 1
	assistant.Sequence = maxSequence.Int64 + 2
	now := nowString()
	user.ConversationID = conversationID
	user.Status = domain.MessageStatusCompleted
	user.CreatedAt = now
	user.UpdatedAt = now
	assistant.ConversationID = conversationID
	assistant.Status = domain.MessageStatusStreaming
	assistant.CreatedAt = now
	assistant.UpdatedAt = now

	insert := `INSERT INTO messages
		(id, conversation_id, sequence, role, content, status, request_id,
		 provider_profile_id, error_code, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, ?)`
	for _, message := range []domain.Message{user, assistant} {
		if _, err := tx.ExecContext(
			ctx,
			insert,
			message.ID,
			message.ConversationID,
			message.Sequence,
			message.Role,
			message.Content,
			message.Status,
			message.RequestID,
			message.ProviderProfileID,
			message.ErrorCode,
			message.CreatedAt,
			message.UpdatedAt,
		); err != nil {
			return domain.Message{}, domain.Message{}, fmt.Errorf("insert message: %w", err)
		}
	}

	if err := touchConversation(ctx, tx, conversationID, now); err != nil {
		return domain.Message{}, domain.Message{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Message{}, domain.Message{}, fmt.Errorf("commit turn: %w", err)
	}
	return user, assistant, nil
}

func (r *Repository) SaveAssistantResult(
	ctx context.Context,
	conversationID string,
	messageID string,
	content string,
	status domain.MessageStatus,
	errorCode string,
) error {
	if err := domain.ValidateTerminalMessageStatus(status); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin assistant result: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := nowString()
	result, err := tx.ExecContext(
		ctx,
		`UPDATE messages
		 SET content = ?, status = ?, error_code = NULLIF(?, ''), updated_at = ?
		 WHERE id = ? AND conversation_id = ? AND status = 'streaming'`,
		content,
		status,
		errorCode,
		now,
		messageID,
		conversationID,
	)
	if err != nil {
		return fmt.Errorf("update assistant result: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read assistant update count: %w", err)
	}
	if affected != 1 {
		return fmt.Errorf("assistant message %s is missing or no longer streaming", messageID)
	}
	if err := touchConversation(ctx, tx, conversationID, now); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit assistant result: %w", err)
	}
	return nil
}

func (r *Repository) ListMessages(
	ctx context.Context,
	conversationID string,
) ([]domain.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, conversation_id, sequence, role, content, status,
			COALESCE(request_id, ''), COALESCE(provider_profile_id, ''),
			COALESCE(error_code, ''), created_at, updated_at
		 FROM messages WHERE conversation_id = ? ORDER BY sequence ASC`,
		conversationID,
	)
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()
	return scanMessages(rows)
}

func (r *Repository) RecentContextMessages(
	ctx context.Context,
	conversationID string,
	limit int,
) ([]domain.Message, error) {
	if limit <= 0 {
		return []domain.Message{}, nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, conversation_id, sequence, role, content, status,
			COALESCE(request_id, ''), COALESCE(provider_profile_id, ''),
			COALESCE(error_code, ''), created_at, updated_at
		 FROM (
			SELECT * FROM messages
			WHERE conversation_id = ? AND status IN ('completed', 'cancelled')
			ORDER BY sequence DESC LIMIT ?
		 ) ORDER BY sequence ASC`,
		conversationID,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("load recent messages: %w", err)
	}
	defer rows.Close()
	return scanMessages(rows)
}

func (r *Repository) ClearConversation(ctx context.Context, conversationID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin clear conversation: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(
		ctx,
		`DELETE FROM messages WHERE conversation_id = ?`,
		conversationID,
	); err != nil {
		return fmt.Errorf("delete conversation messages: %w", err)
	}
	if err := touchConversation(ctx, tx, conversationID, nowString()); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit clear conversation: %w", err)
	}
	return nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}

func (r *Repository) LoadWindowPosition(
	ctx context.Context,
) (domain.WindowPosition, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var value string
	err := r.db.QueryRowContext(
		ctx,
		`SELECT value_json FROM app_settings WHERE key = 'window.pet-position'`,
	).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.WindowPosition{}, false, nil
	}
	if err != nil {
		return domain.WindowPosition{}, false, fmt.Errorf("load window position: %w", err)
	}
	var position domain.WindowPosition
	if err := json.Unmarshal([]byte(value), &position); err != nil {
		return domain.WindowPosition{}, false, fmt.Errorf("decode window position: %w", err)
	}
	return position, true, nil
}

func (r *Repository) SaveWindowPosition(
	ctx context.Context,
	position domain.WindowPosition,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	value, err := json.Marshal(position)
	if err != nil {
		return fmt.Errorf("encode window position: %w", err)
	}
	if _, err := r.db.ExecContext(
		ctx,
		`INSERT INTO app_settings (key, value_json, updated_at)
		 VALUES ('window.pet-position', ?, ?)
		 ON CONFLICT(key) DO UPDATE SET
			value_json = excluded.value_json,
			updated_at = excluded.updated_at`,
		string(value),
		nowString(),
	); err != nil {
		return fmt.Errorf("save window position: %w", err)
	}
	return nil
}

func (r *Repository) migrate(ctx context.Context) error {
	if _, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	entries, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		name := entry.Name()
		versionText, _, ok := strings.Cut(name, "_")
		if !ok {
			return fmt.Errorf("invalid migration name %q", name)
		}
		version, err := strconv.Atoi(versionText)
		if err != nil {
			return fmt.Errorf("invalid migration version %q: %w", name, err)
		}

		var applied int
		if err := r.db.QueryRowContext(
			ctx,
			`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`,
			version,
		).Scan(&applied); err != nil {
			return fmt.Errorf("check migration %q: %w", name, err)
		}
		if applied > 0 {
			continue
		}

		data, err := migrationFiles.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("read migration %q: %w", name, err)
		}
		tx, err := r.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %q: %w", name, err)
		}
		if _, err := tx.ExecContext(ctx, string(data)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply migration %q: %w", name, err)
		}
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)`,
			version,
			name,
			nowString(),
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %q: %w", name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %q: %w", name, err)
		}
	}
	return nil
}

func touchConversation(
	ctx context.Context,
	tx *sql.Tx,
	conversationID string,
	updatedAt string,
) error {
	if _, err := tx.ExecContext(
		ctx,
		`UPDATE conversations SET updated_at = ? WHERE id = ?`,
		updatedAt,
		conversationID,
	); err != nil {
		return fmt.Errorf("touch conversation: %w", err)
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanMessages(rows *sql.Rows) ([]domain.Message, error) {
	messages := make([]domain.Message, 0)
	for rows.Next() {
		message, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate messages: %w", err)
	}
	return messages, nil
}

func scanMessage(scanner rowScanner) (domain.Message, error) {
	var message domain.Message
	if err := scanner.Scan(
		&message.ID,
		&message.ConversationID,
		&message.Sequence,
		&message.Role,
		&message.Content,
		&message.Status,
		&message.RequestID,
		&message.ProviderProfileID,
		&message.ErrorCode,
		&message.CreatedAt,
		&message.UpdatedAt,
	); err != nil {
		return domain.Message{}, fmt.Errorf("scan message: %w", err)
	}
	return message, nil
}

func nowString() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}
