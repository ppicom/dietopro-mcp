package dietopro

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func newTestStore(t *testing.T) *TokenStore {
	t.Helper()
	store, err := NewTokenStore()
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestDefaultSession(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("DIETOPRO_TOKENS", "")
	store := newTestStore(t)
	if _, err := store.Load(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected missing session, got %v", err)
	}
	if err := store.Save(Tokens{"first", "second"}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".config", "dietopro-mcp", "tokens.json")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("unexpected permissions %v", info.Mode())
	}
	if got, err := newTestStore(t).Load(); err != nil || got != (Tokens{"first", "second"}) {
		t.Fatal("saved session was not available to a new client")
	}
}

func TestSessionOverrideAndRotation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom.json")
	t.Setenv("DIETOPRO_TOKENS", path)
	if err := os.WriteFile(path, []byte(`{"token":"old","refresh_token":"original"}`), 0600); err != nil {
		t.Fatal(err)
	}
	first, second := newTestStore(t), newTestStore(t)
	rotated := Tokens{"new", "rotated"}
	var rotations atomic.Int32
	refresh := func(current Tokens) (Tokens, error) {
		if current == rotated {
			return current, nil
		}
		if current != (Tokens{"old", "original"}) {
			return Tokens{}, errors.New("unexpected session")
		}
		rotations.Add(1)
		return rotated, nil
	}
	results := make(chan error, 2)
	go func() { results <- first.Update(refresh) }()
	go func() { results <- second.Update(refresh) }()
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if rotations.Load() != 1 {
		t.Fatal("clients refreshed the same session twice")
	}
	if got, err := first.Load(); err != nil || got != rotated {
		t.Fatal("rotation did not persist both credentials")
	}
}

func TestFailedUpdatesPreserveSession(t *testing.T) {
	t.Setenv("DIETOPRO_TOKENS", filepath.Join(t.TempDir(), "session.json"))
	store := newTestStore(t)
	original := Tokens{"first", "second"}
	if err := store.Save(original); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(Tokens{Access: "partial"}); err == nil {
		t.Fatal("accepted incomplete credentials")
	}
	failure := errors.New("unavailable")
	err := store.Update(func(Tokens) (Tokens, error) { return Tokens{}, failure })
	if !errors.Is(err, failure) {
		t.Fatalf("expected refresh failure, got %v", err)
	}
	if got, err := store.Load(); err != nil || got != original {
		t.Fatal("lost original session")
	}
}

func TestInvalidSessionRedactsCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tokens.json")
	t.Setenv("DIETOPRO_TOKENS", path)
	for _, data := range []string{`{"token":"private"}`, `{"token":"private"`, `{"refresh_token":"private"}`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if got, err := newTestStore(t).Load(); err == nil || strings.Contains(err.Error(), "private") || got != (Tokens{}) {
			t.Fatal("invalid session should fail without exposing credentials")
		}
	}
}
