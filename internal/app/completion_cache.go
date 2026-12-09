package app

import (
	"context"
	"errors"
	"sync"
	"time"

	compDB "github.com/balajz/pgxls/pkg/database"
)

// completionCache publishes snapshots for the current database. A refresh owns
// its connection and is canceled when the database changes or the app exits.
type completionCache struct {
	mu       sync.Mutex
	workers  sync.WaitGroup
	cancel   context.CancelFunc
	snapshot *compDB.DBCache
}

func (c *completionCache) current() *compDB.DBCache {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.snapshot
}

func (c *completionCache) refresh(load func(context.Context, func(*compDB.DBCache))) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cancel != nil {
		c.cancel()
	}
	c.snapshot = nil
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	c.cancel = cancel

	c.workers.Go(func() {
		defer cancel()
		load(ctx, func(snapshot *compDB.DBCache) {
			c.mu.Lock()
			defer c.mu.Unlock()
			if ctx.Err() == nil {
				c.snapshot = snapshot
			}
		})
	})
}

// stop waits for refreshes after the foreground stops scheduling them.
func (c *completionCache) stop() {
	c.mu.Lock()
	if c.cancel != nil {
		c.cancel()
	}
	c.snapshot = nil
	c.mu.Unlock()
	c.workers.Wait()
}

func (p *pgxCLI) refreshCompletions() {
	load := p.client.CompletionLoader()
	if load == nil {
		return
	}
	p.completions.refresh(func(ctx context.Context, publish func(*compDB.DBCache)) {
		if err := load(ctx, publish); err != nil && !errors.Is(ctx.Err(), context.Canceled) {
			p.logger.Warn("could not refresh database completions", "error", err)
		}
	})
}
