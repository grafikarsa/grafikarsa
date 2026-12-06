// Package store provides the generated PostgreSQL queries and transaction
// helpers.
package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store provides the generated queries together with the connection pool and
// transaction helpers.
type Store struct {
	*Queries
	pool *pgxpool.Pool
}

// NewStore creates a Store backed by pool.
//
// The generated code already defines New for *Queries, so this constructor
// cannot be named New.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: New(pool), pool: pool}
}

// Pool returns the underlying connection pool.
func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

// WithTx runs fn in one transaction; commits when fn returns nil, otherwise
// rolls back.
func (s *Store) WithTx(ctx context.Context, fn func(q *Queries) error) error {
	return s.WithTxFunc(ctx, func(_ pgx.Tx, q *Queries) error {
		return fn(q)
	})
}

// WithTxFunc is like WithTx but also exposes the pgx.Tx, which is needed to
// insert River jobs in the same transaction.
func (s *Store) WithTxFunc(ctx context.Context, fn func(tx pgx.Tx, q *Queries) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			panic(p)
		}
	}()

	if err := fn(tx, New(tx)); err != nil {
		if rbErr := tx.Rollback(context.WithoutCancel(ctx)); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			return fmt.Errorf("%w (rollback failed: %w)", err, rbErr)
		}
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		_ = tx.Rollback(context.WithoutCancel(ctx))
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
