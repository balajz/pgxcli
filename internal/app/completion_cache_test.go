package app

import (
	"context"
	"testing"
	"time"

	compDB "github.com/balajz/pgxls/pkg/database"
	"github.com/stretchr/testify/require"
)

func TestCompletionCacheDiscardsLateRefreshAfterSwitch(t *testing.T) {
	var cache completionCache
	t.Cleanup(cache.stop)

	old := &compDB.DBCache{Schemas: map[string]string{"OLD": "old"}}
	oldCanceled := make(chan struct{})
	releaseOld := make(chan struct{})
	t.Cleanup(func() { close(releaseOld) })
	cache.refresh(func(ctx context.Context, publish func(*compDB.DBCache)) {
		publish(old)
		<-ctx.Done()
		close(oldCanceled)
		<-releaseOld
		publish(old)
	})
	require.Eventually(t, func() bool { return cache.current() == old }, time.Second, time.Millisecond)

	newCache := &compDB.DBCache{Schemas: map[string]string{"NEW": "new"}}
	releaseNew := make(chan struct{})
	cache.refresh(func(ctx context.Context, publish func(*compDB.DBCache)) {
		select {
		case <-releaseNew:
			publish(newCache)
		case <-ctx.Done():
		}
	})
	select {
	case <-oldCanceled:
	case <-time.After(time.Second):
		t.Fatal("previous refresh was not canceled")
	}
	require.Nil(t, cache.current())
	close(releaseNew)
	require.Eventually(t, func() bool { return cache.current() == newCache }, time.Second, time.Millisecond)

	// Let the old loader finish while the new snapshot is still active.
	releaseOld <- struct{}{}
	cache.workers.Wait()
	require.Same(t, newCache, cache.current())
}
