package server

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ppicom/dietopro-mcp/internal/dietopro"
	"github.com/ppicom/dietopro-mcp/internal/testutil"
)

type sourceFunc func(context.Context) ([]byte, error)

func (fn sourceFunc) Plan(ctx context.Context) ([]byte, error) { return fn(ctx) }

var fixture = testutil.Recording{Dir: "../../testdata/fixtures"}

func TestFreshness(t *testing.T) {
	now := time.Unix(100, 0)
	var outage error
	calls := 0
	c := NewCache(sourceFunc(func(ctx context.Context) ([]byte, error) {
		calls++
		if outage != nil {
			return nil, outage
		}
		return fixture.Plan(ctx)
	}), time.Minute)
	c.now = func() time.Time { return now }
	ctx := t.Context()
	for _, tc := range []struct {
		force   bool
		failure error
		stale   bool
		count   int
		wantErr error
	}{
		{false, dietopro.ErrUnavailable, false, 1, dietopro.ErrUnavailable},
		{false, nil, false, 2, nil},
		{false, nil, false, 2, nil},
		{true, nil, false, 3, nil},
		{true, dietopro.ErrUnavailable, true, 4, nil},
		{false, nil, false, 5, nil},
		{true, dietopro.ErrSessionExpired, false, 6, dietopro.ErrSessionExpired},
		{false, dietopro.ErrUnavailable, false, 7, dietopro.ErrUnavailable},
	} {
		outage = tc.failure
		w, info, err := c.Get(ctx, tc.force)
		if calls != tc.count || !errors.Is(err, tc.wantErr) || (err == nil) != (w != nil) || info.Stale != tc.stale || (info.Warning != "") != tc.stale {
			t.Fatalf("fetch %d: unexpected status %+v %v", calls, info, err)
		}
	}
	outage = nil
	if _, _, err := c.Get(ctx, false); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	outage = dietopro.ErrUnavailable
	if _, info, err := c.Get(ctx, false); err != nil || !info.Stale || now.Sub(info.FetchedAt) != time.Minute {
		t.Fatal("expired cache should keep the last fetch time during an outage")
	}
}

func TestConcurrentReads(t *testing.T) {
	var calls atomic.Int32
	c := NewCache(sourceFunc(func(ctx context.Context) ([]byte, error) {
		calls.Add(1)
		return fixture.Plan(ctx)
	}), time.Hour)
	ctx := t.Context()
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, _, err := c.Get(ctx, false); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatal("concurrent reads did not share a fetch")
	}
}
