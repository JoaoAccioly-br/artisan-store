package db_test

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/joao-accioly/artisan-store/api/internal/platform/db"
)

func tableExists(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tableName string) bool {
	t.Helper()
	var exists bool
	err := pool.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", "public."+tableName).Scan(&exists)
	require.NoError(t, err)
	return exists
}

func constraintExists(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tableName, constraintName string) bool {
	t.Helper()
	var exists bool
	err := pool.QueryRow(
		ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM pg_constraint c
			JOIN pg_class tbl ON tbl.oid = c.conrelid
			JOIN pg_namespace ns ON ns.oid = tbl.relnamespace
			WHERE ns.nspname = 'public'
			  AND tbl.relname = $1
			  AND c.conname = $2
		)`,
		tableName,
		constraintName,
	).Scan(&exists)
	require.NoError(t, err)
	return exists
}

func assertCatalogSeedSingleton(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	var (
		count         int
		id            string
		storeName     string
		manualStatus  string
		ttlMinutes    int
		autoHideStock bool
	)
	err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM store_settings").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	err = pool.QueryRow(
		ctx,
		"SELECT id::text, store_name, manual_status, pix_reservation_ttl_minutes, auto_hide_out_of_stock FROM store_settings WHERE singleton_key = TRUE",
	).Scan(&id, &storeName, &manualStatus, &ttlMinutes, &autoHideStock)
	require.NoError(t, err)
	assert.Equal(t, "01930000-0000-7000-8000-000000000001", id)
	assert.Equal(t, "Artisan Store Doceria", storeName)
	assert.Equal(t, "auto", manualStatus)
	assert.Equal(t, 15, ttlMinutes)
	assert.True(t, autoHideStock)
}

func TestNewPool_InvalidURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{name: "malformed scheme", url: "://invalid-url"},
		{name: "invalid sslmode", url: "postgres://user:pass@localhost:5432/doceria?sslmode=invalid"},
		{name: "invalid percent escape", url: "postgres://user:pass@localhost:5432/doceria%zz"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pool, err := db.NewPool(context.Background(), tc.url)
			assert.Nil(t, pool)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "parse database url")
		})
	}
}

func TestNewPool_UnreachableDatabase(t *testing.T) {
	t.Run("connection refused on unused port", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		addr := ln.Addr().String()
		require.NoError(t, ln.Close())

		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()

		dsn := fmt.Sprintf("postgres://doceria:secret@%s/doceria?sslmode=disable", addr)
		pool, err := db.NewPool(ctx, dsn)
		assert.Nil(t, pool)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "ping database")
	})

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		pool, err := db.NewPool(ctx, "postgres://doceria:secret@127.0.0.1:5432/doceria?sslmode=disable")
		assert.Nil(t, pool)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "ping database")
	})
}

func TestPostgres_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("pulando teste de integração com Docker no modo -short")
	}

	ctx := context.Background()
	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("doceria_db_test"),
		postgres.WithUsername("doceria"),
		postgres.WithPassword("doceria_test_password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, pgContainer.Terminate(context.Background()))
	})

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := db.NewPool(ctx, connStr)
	require.NoError(t, err)
	defer pool.Close()

	require.NoError(t, pool.Ping(ctx))

	// Aplica todas as migrations (00001_init .. 00006_deliveries_customers_payments) e valida estrutura e seeds.
	require.NoError(t, db.MigrateUp(ctx, pool))

	var value string
	err = pool.QueryRow(ctx, "SELECT value FROM system_metadata WHERE key = 'schema_initialized'").Scan(&value)
	require.NoError(t, err)
	assert.Equal(t, "true", value)
	allTables := []string{
		"system_metadata",
		"users",
		"refresh_tokens",
		"store_settings",
		"categories",
		"products",
		"product_variants",
		"suppliers",
		"materials",
		"recipes",
		"recipe_items",
		"production_batches",
		"stock_movements",
		"orders",
		"order_items",
		"order_stock_reservations",
		"order_idempotency_keys",
		"customers",
		"customer_addresses",
		"delivery_zones",
		"deliveries",
		"payments",
	}
	for _, tbl := range allTables {
		assert.True(t, tableExists(t, ctx, pool, tbl), "expected table %s to exist", tbl)
	}
	assert.True(t, constraintExists(t, ctx, pool, "stock_movements", "fk_stock_movements_order_id"))
	assert.True(t, constraintExists(t, ctx, pool, "orders", "fk_orders_customer_id"))
	assert.True(t, constraintExists(t, ctx, pool, "delivery_zones", "chk_delivery_zones_cep_range"))
	assertCatalogSeedSingleton(t, ctx, pool)

	// Reaplicação idempotente.
	require.NoError(t, db.MigrateUp(ctx, pool))
	assertCatalogSeedSingleton(t, ctx, pool)

	// Passo 1 MigrateDown: reverte apenas 00006_deliveries_customers_payments.sql.
	require.NoError(t, db.MigrateDown(ctx, pool))
	for _, tbl := range []string{"payments", "deliveries", "delivery_zones", "customer_addresses", "customers"} {
		assert.False(t, tableExists(t, ctx, pool, tbl), "expected table %s to be dropped", tbl)
	}
	assert.False(t, constraintExists(t, ctx, pool, "orders", "fk_orders_customer_id"))
	for _, tbl := range []string{
		"order_idempotency_keys",
		"order_stock_reservations",
		"order_items",
		"orders",
		"stock_movements",
		"production_batches",
		"recipe_items",
		"recipes",
		"materials",
		"suppliers",
		"product_variants",
		"products",
		"categories",
		"store_settings",
		"refresh_tokens",
		"users",
		"system_metadata",
	} {
		assert.True(t, tableExists(t, ctx, pool, tbl), "expected table %s to remain", tbl)
	}

	// Passo 2 MigrateDown: reverte apenas 00005_orders.sql.
	require.NoError(t, db.MigrateDown(ctx, pool))
	for _, tbl := range []string{"order_idempotency_keys", "order_stock_reservations", "order_items", "orders"} {
		assert.False(t, tableExists(t, ctx, pool, tbl), "expected table %s to be dropped", tbl)
	}
	assert.False(t, constraintExists(t, ctx, pool, "stock_movements", "fk_stock_movements_order_id"))
	for _, tbl := range []string{
		"stock_movements",
		"production_batches",
		"recipe_items",
		"recipes",
		"materials",
		"suppliers",
		"product_variants",
		"products",
		"categories",
		"store_settings",
		"refresh_tokens",
		"users",
		"system_metadata",
	} {
		assert.True(t, tableExists(t, ctx, pool, tbl), "expected table %s to remain", tbl)
	}

	// Passo 3 MigrateDown: reverte apenas 00004_inventory_production.sql.
	require.NoError(t, db.MigrateDown(ctx, pool))
	for _, tbl := range []string{"stock_movements", "production_batches", "recipe_items", "recipes", "materials", "suppliers"} {
		assert.False(t, tableExists(t, ctx, pool, tbl), "expected table %s to be dropped", tbl)
	}
	for _, tbl := range []string{"product_variants", "products", "categories", "store_settings", "refresh_tokens", "users", "system_metadata"} {
		assert.True(t, tableExists(t, ctx, pool, tbl), "expected table %s to remain", tbl)
	}

	// Passo 4 MigrateDown: reverte apenas 00003_catalog.sql.
	require.NoError(t, db.MigrateDown(ctx, pool))
	assert.False(t, tableExists(t, ctx, pool, "product_variants"))
	assert.False(t, tableExists(t, ctx, pool, "products"))
	assert.False(t, tableExists(t, ctx, pool, "categories"))
	assert.False(t, tableExists(t, ctx, pool, "store_settings"))
	assert.True(t, tableExists(t, ctx, pool, "refresh_tokens"))
	assert.True(t, tableExists(t, ctx, pool, "users"))
	assert.True(t, tableExists(t, ctx, pool, "system_metadata"))

	// Passo 5 MigrateDown: reverte apenas 00002_users.sql.
	require.NoError(t, db.MigrateDown(ctx, pool))
	assert.False(t, tableExists(t, ctx, pool, "refresh_tokens"))
	assert.False(t, tableExists(t, ctx, pool, "users"))
	assert.True(t, tableExists(t, ctx, pool, "system_metadata"))

	// Passo 6 MigrateDown: reverte 00001_init.sql.
	require.NoError(t, db.MigrateDown(ctx, pool))
	assert.False(t, tableExists(t, ctx, pool, "system_metadata"))

	// Sobe novamente para garantir reversibilidade completa de todas as migrations e restauração do seed.
	require.NoError(t, db.MigrateUp(ctx, pool))
	for _, tbl := range allTables {
		assert.True(t, tableExists(t, ctx, pool, tbl), "expected table %s to exist after re-up", tbl)
	}
	assert.True(t, constraintExists(t, ctx, pool, "stock_movements", "fk_stock_movements_order_id"))
	assert.True(t, constraintExists(t, ctx, pool, "orders", "fk_orders_customer_id"))
	assertCatalogSeedSingleton(t, ctx, pool)

	// Pool fechado deve falhar nas operações de migration.
	pool.Close()
	err = db.MigrateUp(ctx, pool)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "execute migrations")

	err = db.MigrateDown(ctx, pool)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "execute migrations")
}
