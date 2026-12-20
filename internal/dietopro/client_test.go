package dietopro

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const fresh = "test.eyJleHAiOjQxMDI0NDQ4MDB9.signature"

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	t.Setenv("DIETOPRO_TOKENS", filepath.Join(t.TempDir(), "tokens.json"))
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := NewClient(newTestStore(t), "test")
	client.baseURL = server.URL
	return client
}

func TestLogin(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/api/login_check" || r.Header.Get("X-Token-Mode") != "short" ||
			r.ParseMultipartForm(1024) != nil || r.FormValue("_username") != "patient" || r.FormValue("_password") != "example" {
			t.Error("invalid login form")
		}
		_ = json.NewEncoder(w).Encode(Tokens{fresh, "initial"})
	})
	if err := client.Login(t.Context(), "patient", "example"); err != nil {
		t.Fatal(err)
	}
	if got, err := client.store.Load(); err != nil || got != (Tokens{fresh, "initial"}) {
		t.Fatal("login did not save both tokens")
	}
}

func TestPlanRefresh(t *testing.T) {
	for _, tc := range []struct {
		name, access                    string
		refreshStatus, planStatus, gets int
		wantErr                         error
	}{
		{"expired", "test.eyJleHAiOjF9.sig", 200, 200, 1, nil},
		{"unauthorized", fresh + "old", 200, 401, 2, nil},
		{"rejected", "expired", 401, 200, 0, ErrSessionExpired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var gets, refreshes atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Method + " " + r.URL.Path {
				case "GET /api/paciente/plan":
					want := fresh
					if gets.Add(1) == 1 && tc.planStatus == 401 {
						want = tc.access
						w.WriteHeader(tc.planStatus)
					}
					if r.Header.Get("Authorization") != "Bearer "+want {
						t.Error("unexpected bearer token")
					}
				case "POST /api/paciente/token/refresh":
					refreshes.Add(1)
					var data map[string]string
					if r.Header.Get("X-Token-Mode") != "short" || json.NewDecoder(r.Body).Decode(&data) != nil || data["refresh_token"] != "initial" {
						t.Error("unexpected refresh request")
					}
					w.WriteHeader(tc.refreshStatus)
					_ = json.NewEncoder(w).Encode(Tokens{fresh, "rotated"})
				default:
					t.Error("unexpected request")
				}
			})
			if err := client.store.Save(Tokens{tc.access, "initial"}); err != nil {
				t.Fatal(err)
			}
			_, err := client.Plan(t.Context())
			if !errors.Is(err, tc.wantErr) || int(gets.Load()) != tc.gets || refreshes.Load() != 1 {
				t.Fatalf("plan error %v, GETs %d, refreshes %d", err, gets.Load(), refreshes.Load())
			}
			want := Tokens{fresh, "rotated"}
			if tc.wantErr != nil {
				want = Tokens{tc.access, "initial"}
			}
			if got, err := client.store.Load(); err != nil || got != want {
				t.Fatal("unexpected persisted session")
			}
		})
	}
}

func TestCheckSession(t *testing.T) {
	for _, status := range []int{200, 503} {
		client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+fresh {
				t.Error("expected authenticated request")
			}
			w.WriteHeader(status)
			_, _ = w.Write([]byte("private"))
		})
		if err := client.store.Save(Tokens{fresh, "initial"}); err != nil {
			t.Fatal(err)
		}
		err := client.CheckSession(t.Context())
		if (err == nil) != (status == 200) || err != nil && strings.Contains(err.Error(), "private") {
			t.Fatal("unexpected session status or exposed response")
		}
	}
}

func TestPlanRetriesDroppedConnection(t *testing.T) {
	var count atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		if count.Add(1) == 1 {
			panic(http.ErrAbortHandler)
		}
		_, _ = w.Write([]byte("ok"))
	})
	if err := client.store.Save(Tokens{fresh, "initial"}); err != nil {
		t.Fatal(err)
	}
	if data, err := client.Plan(t.Context()); err != nil || string(data) != "ok" || count.Load() != 2 {
		t.Fatalf("expected recovery after disconnection: %v", err)
	}
}

func TestRefreshOutage(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(503) })
	if err := client.store.Save(Tokens{"old", "initial"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Plan(t.Context()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("expected temporary failure: %v", err)
	}
}

func TestNearExpirySharedByClients(t *testing.T) {
	var count atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			count.Add(1)
			_ = json.NewEncoder(w).Encode(Tokens{fresh, "rotated"})
		case "GET":
			if r.Header.Get("Authorization") != "Bearer "+fresh {
				t.Error("used an access token about to expire")
			}
		default:
			t.Error("unexpected method")
		}
	})
	claims, err := json.Marshal(map[string]int64{"exp": time.Now().Add(20 * time.Second).Unix()})
	if err != nil {
		t.Fatal(err)
	}
	access := "test." + base64.RawURLEncoding.EncodeToString(claims) + ".sig"
	if err := client.store.Save(Tokens{access, "initial"}); err != nil {
		t.Fatal(err)
	}
	peer := NewClient(newTestStore(t), "test")
	peer.baseURL = client.baseURL
	ctx := t.Context()
	done := make(chan error, 2)
	for _, c := range []*Client{client, peer} {
		go func() { _, err := c.Plan(ctx); done <- err }()
	}
	for range 2 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	if count.Load() != 1 {
		t.Fatal("expected exactly one refresh")
	}
}

func TestUnauthorizedRetryStops(t *testing.T) {
	var reads atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			_ = json.NewEncoder(w).Encode(Tokens{fresh, "rotated"})
			return
		}
		if reads.Add(1) > 2 {
			w.WriteHeader(500)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	})
	if err := client.store.Save(Tokens{fresh, "initial"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Plan(t.Context()); err == nil || reads.Load() != 2 {
		t.Fatal("expected a single retry")
	}
}
