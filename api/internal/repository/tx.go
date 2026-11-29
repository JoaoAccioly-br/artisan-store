package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/joao-accioly/artisan-store/api/internal/repository/sqlc"
)

const rollbackTimeout = 5 * time.Second

// TxBeginner abstrai a criação de transações PostgreSQL (implementado por *pgxpool.Pool e *pgx.Conn).
type TxBeginner interface {
	BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error)
}

// WithTx executa uma função dentro de uma transação PostgreSQL usando queries geradas pelo sqlc,
// fazendo rollback automático em erro/panic (com contexto destacado para sobreviver a cancelamento)
// e commit se bem-sucedida.
func WithTx(ctx context.Context, beginner TxBeginner, fn func(q *sqlc.Queries) error) error {
	tx, err := beginner.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	rollback := func() error {
		rbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
		defer cancel()
		rbErr := tx.Rollback(rbCtx)
		if rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			return rbErr
		}
		return nil
	}

	defer func() {
		if p := recover(); p != nil {
			if rbErr := rollback(); rbErr != nil {
				panic(fmt.Errorf("panic (%v) and rollback error (%w)", p, rbErr))
			}
			panic(p)
		}
	}()

	q := sqlc.New(tx)
	if err := fn(q); err != nil {
		if rbErr := rollback(); rbErr != nil {
			return fmt.Errorf("tx error (%w) and rollback error (%w)", err, rbErr)
		}
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
