package secrets

import (
	"fmt"
	"testing"
	"time"
)

func TestWinCredStoreRoundTrip(t *testing.T) {
	store := NewWinCredStore()
	profileID := fmt.Sprintf("codex-test-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_ = store.DeleteAPIKey(profileID)
	})

	const testKey = "jarvis-test-key-not-real"
	if err := store.SaveAPIKey(profileID, testKey); err != nil {
		t.Fatalf("SaveAPIKey() error = %v", err)
	}

	hasKey, err := store.HasAPIKey(profileID)
	if err != nil {
		t.Fatalf("HasAPIKey() error = %v", err)
	}
	if !hasKey {
		t.Fatal("HasAPIKey() = false after save")
	}

	loaded, err := store.LoadAPIKey(profileID)
	if err != nil {
		t.Fatalf("LoadAPIKey() error = %v", err)
	}
	if loaded != testKey {
		t.Fatal("LoadAPIKey() returned a different key")
	}

	if err := store.DeleteAPIKey(profileID); err != nil {
		t.Fatalf("DeleteAPIKey() error = %v", err)
	}
	hasKey, err = store.HasAPIKey(profileID)
	if err != nil {
		t.Fatalf("HasAPIKey() after delete error = %v", err)
	}
	if hasKey {
		t.Fatal("HasAPIKey() = true after delete")
	}
}
