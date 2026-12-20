package dietopro

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

type Tokens struct {
	Access  string `json:"token"`
	Refresh string `json:"refresh_token"`
}

func (t Tokens) valid() bool {
	return strings.TrimSpace(t.Access) != "" && strings.TrimSpace(t.Refresh) != ""
}

type TokenStore struct {
	path string
	mu   sync.Mutex
}

func NewTokenStore() (*TokenStore, error) {
	path := os.Getenv("DIETOPRO_TOKENS")
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		path = filepath.Join(home, ".config", "dietopro-mcp", "tokens.json")
	}
	return &TokenStore{path: path}, nil
}

func (s *TokenStore) Load() (Tokens, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return Tokens{}, err
	}
	var tokens Tokens
	if json.Unmarshal(data, &tokens) != nil || !tokens.valid() {
		return Tokens{}, errors.New("invalid Dietopro session file, run dietopro-mcp login")
	}
	return tokens, nil
}

func (s *TokenStore) withLock(action func() error) (err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	lock, err := os.OpenFile(s.path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	return action()
}

func (s *TokenStore) Save(tokens Tokens) error {
	return s.withLock(func() error { return s.write(tokens) })
}

// Update reads the latest session under an exclusive lock. Returning the same
// tokens skips the write when another process has already refreshed them.
func (s *TokenStore) Update(change func(Tokens) (Tokens, error)) error {
	return s.withLock(func() error {
		current, err := s.Load()
		if err != nil {
			return err
		}
		next, err := change(current)
		if err != nil || next == current {
			return err
		}
		return s.write(next)
	})
}

func (s *TokenStore) write(tokens Tokens) error {
	if !tokens.valid() {
		return errors.New("incomplete Dietopro session")
	}
	file, err := os.CreateTemp(filepath.Dir(s.path), ".tokens-*")
	if err != nil {
		return err
	}
	writeErr := json.NewEncoder(file).Encode(tokens)
	closeErr := file.Close()
	err = errors.Join(writeErr, closeErr)
	if err == nil {
		err = os.Rename(file.Name(), s.path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(file.Name()))
	}
	return nil
}
