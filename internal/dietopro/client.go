package dietopro

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"strings"
	"syscall"
	"time"
)

var ErrUnavailable = errors.New("service is temporarily unavailable, retry later")

func transportError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var network *net.OpError
	var timeout net.Error
	if errors.As(err, &network) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) || errors.Is(err, syscall.ECONNRESET) || (errors.As(err, &timeout) && timeout.Timeout()) {
		return ErrUnavailable
	}
	return errors.New("connection to Dietopro failed")
}

func unavailable(status int) bool {
	return status == 408 || status == 429 || status >= 500
}

var ErrSessionExpired = errors.New("session expired. Run dietopro-mcp login to sign in again")

type Client struct {
	store          *TokenStore
	baseURL, agent string
	http           *http.Client
}

func NewClient(store *TokenStore, version string) *Client {
	return &Client{
		store: store, baseURL: "https://dietopro.com", agent: "dietopro-mcp/" + version,
		http: &http.Client{
			Timeout:       30 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (c *Client) Login(ctx context.Context, username, password string) error {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := errors.Join(form.WriteField("_username", username), form.WriteField("_password", password), form.Close()); err != nil {
		return err
	}
	tokens, err := c.exchange(ctx, "/api/login_check", form.FormDataContentType(), &body)
	if err != nil {
		return err
	}
	return c.store.Save(tokens)
}

const refreshPath = "/api/paciente/token/refresh"

func (c *Client) exchange(ctx context.Context, path, contentType string, body io.Reader) (Tokens, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, body)
	if err != nil {
		return Tokens{}, err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Token-Mode", "short")
	req.Header.Set("User-Agent", c.agent)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return Tokens{}, transportError(ctx, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if unavailable(resp.StatusCode) {
		return Tokens{}, ErrUnavailable
	}
	switch resp.StatusCode {
	case 400, 401, 403:
		if path == refreshPath {
			return Tokens{}, ErrSessionExpired
		}
		return Tokens{}, errors.New("login rejected by Dietopro")
	case 200:
		var pair Tokens
		if json.NewDecoder(resp.Body).Decode(&pair) != nil || !pair.valid() {
			return Tokens{}, errors.New("invalid Dietopro authentication response")
		}
		return pair, nil
	default:
		return Tokens{}, fmt.Errorf("authentication failed (HTTP %d)", resp.StatusCode)
	}
}

func expiring(token string) bool {
	_, rest, _ := strings.Cut(token, ".")
	payload, _, ok := strings.Cut(rest, ".")
	data, err := base64.RawURLEncoding.DecodeString(payload)
	var claims struct{ Exp int64 }
	return !ok || err != nil || json.Unmarshal(data, &claims) != nil ||
		time.Until(time.Unix(claims.Exp, 0)) < 30*time.Second
}

func (c *Client) refresh(ctx context.Context, previous Tokens) (Tokens, error) {
	err := c.store.Update(func(current Tokens) (Tokens, error) {
		if current != previous {
			return current, nil
		}
		var body bytes.Buffer
		if err := json.NewEncoder(&body).Encode(map[string]string{"refresh_token": current.Refresh}); err != nil {
			return Tokens{}, err
		}
		return c.exchange(ctx, refreshPath, "application/json", &body)
	})
	if err != nil {
		return Tokens{}, err
	}
	return c.store.Load()
}

func (c *Client) Plan(ctx context.Context) ([]byte, error) {
	body, err := c.openPlan(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = body.Close() }()
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, transportError(ctx, err)
	}
	return data, nil
}

func (c *Client) CheckSession(ctx context.Context) error {
	body, err := c.openPlan(ctx)
	if err != nil {
		return err
	}
	return body.Close()
}

func (c *Client) openPlan(ctx context.Context) (io.ReadCloser, error) {
	tokens, err := c.store.Load()
	if err != nil {
		return nil, err
	}
	if expiring(tokens.Access) {
		tokens, err = c.refresh(ctx, tokens)
		if err != nil {
			return nil, err
		}
	}
	retried, refreshed := false, false
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/paciente/plan", nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+tokens.Access)
		req.Header.Set("User-Agent", c.agent)
		req.Header.Set("Accept", "application/json")
		resp, err := c.http.Do(req)
		if err != nil {
			err = transportError(ctx, err)
			if !retried && errors.Is(err, ErrUnavailable) {
				retried = true
				continue
			}
			return nil, err
		}
		if resp.StatusCode == http.StatusOK {
			return resp.Body, nil
		}
		_ = resp.Body.Close()
		if unavailable(resp.StatusCode) {
			return nil, ErrUnavailable
		}
		if resp.StatusCode != http.StatusUnauthorized || refreshed {
			return nil, fmt.Errorf("plan request failed (HTTP %d)", resp.StatusCode)
		}
		refreshed = true
		tokens, err = c.refresh(ctx, tokens)
		if err != nil {
			return nil, err
		}
	}
}
