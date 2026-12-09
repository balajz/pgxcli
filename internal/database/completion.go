package database

import (
	"context"
	"time"

	compDB "github.com/balajz/pgxls/pkg/database"
	"github.com/jackc/pgx/v5"
)

// CompletionLoader snapshots the foreground connection settings. The returned
// loader uses a short-lived connection to the same database and publishes the
// primary cache before fetching additional column metadata.
func (c *Client) CompletionLoader() func(context.Context, func(*compDB.DBCache)) error {
	if c.executor == nil {
		return nil
	}
	cfg := c.executor.conn.Config()
	return func(ctx context.Context, publish func(*compDB.DBCache)) error {
		return loadCompletionCache(ctx, cfg, publish)
	}
}

func loadCompletionCache(ctx context.Context, cfg *pgx.ConnConfig, publish func(*compDB.DBCache)) error {
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = conn.Close(ctx)
	}()

	generator := compDB.NewDBCacheUpdater(compDB.NewPostgreSQLDBRepository(conn))
	cache, err := generator.GenerateDBCachePrimary(ctx)
	if err != nil {
		return err
	}
	publish(cache)

	columns, err := generator.GenerateDBCacheSecondary(ctx)
	if err != nil {
		return err
	}
	extended := *cache
	extended.ColumnsWithParent = columns
	publish(&extended)
	return nil
}
