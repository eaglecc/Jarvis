CREATE TABLE conversations (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    is_default INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE UNIQUE INDEX conversations_one_default
    ON conversations (is_default)
    WHERE is_default = 1;

CREATE TABLE messages (
    id TEXT PRIMARY KEY,
    conversation_id TEXT NOT NULL,
    sequence INTEGER NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('system', 'user', 'assistant')),
    content TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL CHECK (
        status IN ('streaming', 'completed', 'cancelled', 'failed', 'interrupted')
    ),
    request_id TEXT,
    provider_profile_id TEXT,
    error_code TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    FOREIGN KEY (conversation_id) REFERENCES conversations (id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX messages_conversation_sequence
    ON messages (conversation_id, sequence);

CREATE INDEX messages_request_id ON messages (request_id);

CREATE INDEX messages_conversation_status
    ON messages (conversation_id, status);
