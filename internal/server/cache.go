package server

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/ppicom/dietopro-mcp/internal/dietopro"
	"github.com/ppicom/dietopro-mcp/internal/plan"
)

type Source interface {
	Plan(context.Context) ([]byte, error)
}

type Freshness struct {
	FetchedAt time.Time `json:"fetched_at"`
	Stale     bool      `json:"stale"`
	Warning   string    `json:"warning,omitempty"`
}

type snapshot struct {
	week *plan.Week
	info Freshness
}

type fetch struct {
	done   chan struct{}
	result snapshot
	err    error
}

type Cache struct {
	source  Source
	ttl     time.Duration
	now     func() time.Time
	mu      sync.Mutex
	last    snapshot
	pending *fetch
}

func NewCache(source Source, ttl time.Duration) *Cache {
	return &Cache{source: source, ttl: ttl, now: time.Now}
}

func (c *Cache) Get(ctx context.Context, refresh bool) (*plan.Week, Freshness, error) {
	c.mu.Lock()
	if f := c.pending; f != nil {
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, Freshness{}, ctx.Err()
		case <-f.done:
			return f.result.week, f.result.info, f.err
		}
	}
	if !refresh && c.last.week != nil && !c.last.info.Stale && c.now().Sub(c.last.info.FetchedAt) < c.ttl {
		result := c.last
		c.mu.Unlock()
		return result.week, result.info, nil
	}
	f := &fetch{done: make(chan struct{})}
	c.pending = f
	c.mu.Unlock()

	data, err := c.source.Plan(ctx)
	var w *plan.Week
	if err == nil {
		w, err = plan.Parse(data)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case err == nil:
		c.last = snapshot{w, Freshness{FetchedAt: c.now().UTC()}}
	case errors.Is(err, dietopro.ErrUnavailable) && c.last.week != nil:
		c.last.info.Stale = true
		c.last.info.Warning = "Dietopro is unavailable. This cached plan may be out of date."
		err = nil
	case !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded):
		c.last = snapshot{}
	}
	if err == nil {
		f.result = c.last
	}
	f.err = err
	c.pending = nil
	close(f.done)
	return f.result.week, f.result.info, err
}
