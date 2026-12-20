package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCredentials(t *testing.T) {
	var prompts bytes.Buffer
	user, password, err := credentials(strings.NewReader(" patient \n"), &prompts, func() ([]byte, error) {
		return []byte(" example "), nil
	})
	if err != nil || user != "patient" || password != " example " {
		t.Fatal("expected a trimmed username and unchanged password")
	}
	if strings.Contains(prompts.String(), "example") {
		t.Fatal("password appeared in terminal output")
	}
}

func TestIncompleteCredentials(t *testing.T) {
	for _, tc := range []struct {
		user, password string
		err            error
	}{
		{"  \n", "example", nil},
		{"patient", "example", nil},
		{"patient\n", "", nil},
		{"patient\n", "example", errors.New("example")},
	} {
		var prompts bytes.Buffer
		_, secret, err := credentials(strings.NewReader(tc.user), &prompts, func() ([]byte, error) {
			return []byte(tc.password), tc.err
		})
		if err == nil || secret != "" || strings.Contains(err.Error()+prompts.String(), "example") {
			t.Fatal("incomplete credentials should fail without exposing input")
		}
	}
}

func TestStatusWithoutUsableSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tokens.json")
	t.Setenv("DIETOPRO_TOKENS", path)
	for _, data := range []string{"", `{"token":"private"}`} {
		if data != "" {
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
		var out bytes.Buffer
		err := run([]string{"status"}, &out)
		if err == nil || !strings.Contains(err.Error(), "dietopro-mcp login") || strings.Contains(err.Error(), "private") || out.Len() != 0 {
			t.Fatal("expected login guidance without any session details")
		}
	}
}

func TestRejectedSession(t *testing.T) {
	var out bytes.Buffer
	rejection := errors.New("login rejected")
	if err := reportSession(&out, rejection); !errors.Is(err, rejection) || out.Len() != 0 {
		t.Fatal("rejected login must fail without reporting success")
	}
}
