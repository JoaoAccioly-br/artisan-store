package db

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"

	"github.com/joao-accioly/artisan-store/api/db/migrations"
)

// NewPool abre e valida um pool de conexões PostgreSQL usando pgx/v5,
// preservando parâmetros de pool definidos explicitamente na DSN e aplicando timeouts defensivos.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}

	var dsnParams url.Values
	if parsedURL, parseErr := url.Parse(databaseURL); parseErr == nil {
		dsnParams = parsedURL.Query()
	}

	if !dsnParams.Has("pool_max_conns") {
		cfg.MaxConns = 20
	}
	if !dsnParams.Has("pool_min_conns") {
		cfg.MinConns = 2
	}
	if !dsnParams.Has("pool_max_conn_lifetime") {
		cfg.MaxConnLifetime = 30 * time.Minute
	}
	if !dsnParams.Has("pool_max_conn_lifetime_jitter") {
		cfg.MaxConnLifetimeJitter = 5 * time.Minute
	}
	if !dsnParams.Has("pool_max_conn_idle_time") {
		cfg.MaxConnIdleTime = 5 * time.Minute
	}
	if !dsnParams.Has("pool_health_check_period") {
		cfg.HealthCheckPeriod = 30 * time.Second
	}
	if cfg.ConnConfig.ConnectTimeout == 0 {
		cfg.ConnConfig.ConnectTimeout = 5 * time.Second
	}

	if cfg.ConnConfig.RuntimeParams == nil {
		cfg.ConnConfig.RuntimeParams = make(map[string]string)
	}
	setDefaultRuntimeParam(cfg.ConnConfig.RuntimeParams, "statement_timeout", "15000")
	setDefaultRuntimeParam(cfg.ConnConfig.RuntimeParams, "lock_timeout", "5000")
	setDefaultRuntimeParam(cfg.ConnConfig.RuntimeParams, "idle_in_transaction_session_timeout", "30000")

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pool, nil
}

func setDefaultRuntimeParam(params map[string]string, key, value string) {
	if _, exists := params[key]; !exists {
		params[key] = value
	}
}

// MigrateUp aplica todas as migrations SQL pendentes via goose usando lock de sessão PostgreSQL.
func MigrateUp(ctx context.Context, pool *pgxpool.Pool) error {
	return runGoose(ctx, pool, func(provider *goose.Provider) error {
		_, err := provider.Up(ctx)
		return err
	})
}

// MigrateDown reverte a última migration aplicada via goose usando lock de sessão PostgreSQL.
func MigrateDown(ctx context.Context, pool *pgxpool.Pool) error {
	return runGoose(ctx, pool, func(provider *goose.Provider) error {
		_, err := provider.Down(ctx)
		return err
	})
}

func runGoose(_ context.Context, pool *pgxpool.Pool, fn func(*goose.Provider) error) (err error) {
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() {
		if closeErr := sqlDB.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close migration db: %w", closeErr)
		}
	}()

	sessionLocker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("create goose postgres locker: %w", err)
	}

	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		sqlDB,
		migrations.FS,
		goose.WithSessionLocker(sessionLocker),
	)
	if err != nil {
		return fmt.Errorf("create goose provider: %w", err)
	}

	if err := fn(provider); err != nil {
		return fmt.Errorf("execute migrations: %w", err)
	}

	return nil
}
