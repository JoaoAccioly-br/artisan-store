package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/joao-accioly/artisan-store/api/internal/repository"
	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

type fakeTxBeginner struct {
	tx  pgx.Tx
	err error
}

func (f *fakeTxBeginner) BeginTx(_ context.Context, _ pgx.TxOptions) (pgx.Tx, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.tx, nil
}

type fakeTx struct {
	commitCalled   bool
	commitErr      error
	rollbackCalled bool
	rollbackCtxErr error
	rollbackHasDL  bool
	rollbackErr    error
}

func (f *fakeTx) Begin(_ context.Context) (pgx.Tx, error) { return nil, errors.New("not implemented") }
func (f *fakeTx) Commit(_ context.Context) error {
	f.commitCalled = true
	return f.commitErr
}
func (f *fakeTx) Rollback(ctx context.Context) error {
	f.rollbackCalled = true
	f.rollbackCtxErr = ctx.Err()
	_, f.rollbackHasDL = ctx.Deadline()
	return f.rollbackErr
}
func (f *fakeTx) CopyFrom(_ context.Context, _ pgx.Identifier, _ []string, _ pgx.CopyFromSource) (int64, error) {
	return 0, nil
}
func (f *fakeTx) SendBatch(_ context.Context, _ *pgx.Batch) pgx.BatchResults { return nil }
func (f *fakeTx) LargeObjects() pgx.LargeObjects                             { return pgx.LargeObjects{} }
func (f *fakeTx) Prepare(_ context.Context, _, _ string) (*pgconn.StatementDescription, error) {
	return nil, nil
}
func (f *fakeTx) Exec(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (f *fakeTx) Query(_ context.Context, _ string, _ ...any) (pgx.Rows, error) { return nil, nil }
func (f *fakeTx) QueryRow(_ context.Context, _ string, _ ...any) pgx.Row        { return nil }
func (f *fakeTx) Conn() *pgx.Conn                                               { return nil }

func TestWithTx(t *testing.T) {
	t.Run("commits when callback succeeds", func(t *testing.T) {
		tx := &fakeTx{}
		err := repository.WithTx(context.Background(), &fakeTxBeginner{tx: tx}, func(q *sqlc.Queries) error {
			assert.NotNil(t, q)
			return nil
		})
		require.NoError(t, err)
		assert.True(t, tx.commitCalled)
		assert.False(t, tx.rollbackCalled)
	})

	t.Run("rolls back and preserves error when callback fails", func(t *testing.T) {
		tx := &fakeTx{}
		sentinel := errors.New("boom")

		err := repository.WithTx(context.Background(), &fakeTxBeginner{tx: tx}, func(_ *sqlc.Queries) error {
			return sentinel
		})
		require.ErrorIs(t, err, sentinel)
		assert.False(t, tx.commitCalled)
		assert.True(t, tx.rollbackCalled)
		assert.NoError(t, tx.rollbackCtxErr)
		assert.True(t, tx.rollbackHasDL)
	})

	t.Run("rolls back with detached timeout context even when parent context is canceled", func(t *testing.T) {
		tx := &fakeTx{}
		ctx, cancel := context.WithCancel(context.Background())

		err := repository.WithTx(ctx, &fakeTxBeginner{tx: tx}, func(_ *sqlc.Queries) error {
			cancel()
			return context.Canceled
		})
		require.ErrorIs(t, err, context.Canceled)
		assert.True(t, tx.rollbackCalled)
		assert.NoError(t, tx.rollbackCtxErr, "rollback deve usar contexto destacado com WithoutCancel")
		assert.True(t, tx.rollbackHasDL, "rollback deve possuir deadline explícito")
	})

	t.Run("ignores pgx.ErrTxClosed during rollback", func(t *testing.T) {
		tx := &fakeTx{rollbackErr: pgx.ErrTxClosed}
		sentinel := errors.New("query failed")

		err := repository.WithTx(context.Background(), &fakeTxBeginner{tx: tx}, func(_ *sqlc.Queries) error {
			return sentinel
		})
		require.ErrorIs(t, err, sentinel)
		assert.Equal(t, sentinel, err)
	})

	t.Run("rolls back and re-panics on panic inside callback", func(t *testing.T) {
		tx := &fakeTx{}
		assert.PanicsWithValue(t, "unexpected panic", func() {
			_ = repository.WithTx(context.Background(), &fakeTxBeginner{tx: tx}, func(_ *sqlc.Queries) error {
				panic("unexpected panic")
			})
		})
		assert.True(t, tx.rollbackCalled)
		assert.False(t, tx.commitCalled)
	})

	t.Run("propagates begin error", func(t *testing.T) {
		beginErr := errors.New("pool exhausted")
		err := repository.WithTx(context.Background(), &fakeTxBeginner{err: beginErr}, func(_ *sqlc.Queries) error {
			t.Fatal("callback não deveria ser chamado")
			return nil
		})
		require.ErrorIs(t, err, beginErr)
	})
}
