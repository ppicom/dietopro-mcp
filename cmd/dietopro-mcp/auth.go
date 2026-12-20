package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"github.com/ppicom/dietopro-mcp/internal/dietopro"
	"golang.org/x/term"
)

func authenticate(ctx context.Context, command string, out io.Writer) error {
	store, err := dietopro.NewTokenStore()
	if err != nil {
		return err
	}
	client := dietopro.NewClient(store, version)
	if command == "login" {
		fd := int(os.Stdin.Fd())
		if !term.IsTerminal(fd) {
			return errors.New("run dietopro-mcp login in an interactive terminal")
		}
		user, password, err := credentials(os.Stdin, os.Stderr, func() ([]byte, error) {
			return readPassword(fd)
		})
		if err != nil {
			return err
		}
		return reportSession(out, client.Login(ctx, user, password))
	} else {
		err = client.CheckSession(ctx)
		if errors.Is(err, os.ErrNotExist) {
			return errors.New("no saved session. Run dietopro-mcp login to sign in")
		}
	}
	return reportSession(out, err)
}

func reportSession(out io.Writer, err error) error {
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "Signed in to Dietopro.")
	return err
}

func credentials(in io.Reader, prompts io.Writer, password func() ([]byte, error)) (string, string, error) {
	if _, err := fmt.Fprint(prompts, "Username: "); err != nil {
		return "", "", err
	}
	user, err := bufio.NewReader(in).ReadString('\n')
	if err != nil {
		return "", "", errors.New("could not read username")
	}
	user = strings.TrimSpace(user)
	if user == "" {
		return "", "", errors.New("username is required")
	}
	if _, err := fmt.Fprint(prompts, "Password: "); err != nil {
		return "", "", err
	}
	secret, err := password()
	defer clear(secret)
	_, _ = fmt.Fprintln(prompts)
	if err != nil {
		return "", "", errors.New("could not read password")
	}
	if len(secret) == 0 {
		return "", "", errors.New("password is required")
	}
	return user, string(secret), nil
}

func readPassword(fd int) ([]byte, error) {
	state, err := term.GetState(fd)
	if err != nil {
		return nil, err
	}
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-interrupt:
			_ = term.Restore(fd, state)
			os.Exit(130)
		case <-done:
		}
	}()
	return term.ReadPassword(fd)
}
