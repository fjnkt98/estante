package postgres

import (
	"context"
	"fmt"

	"github.com/fjnkt98/estante/backend/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func Open(ctx context.Context, databaseURL string) (*DB, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &DB{pool: pool, q: db.New(pool)}, nil
}

func (d *DB) Close() {
	d.pool.Close()
}

func (d *DB) Queries() *db.Queries {
	return d.q
}

func (d *DB) InTx(ctx context.Context, fn func(*db.Queries) error) error {
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(d.q.WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (d *DB) WithTenant[T any](ctx context.Context, tenantID uuid.UUID, fn func(*db.Queries) (T, error)) (T, error) {
	var zero T
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return zero, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", tenantID.String()); err != nil {
		return zero, fmt.Errorf("set tenant: %w", err)
	}
	result, err := fn(d.q.WithTx(tx))
	if err != nil {
		return zero, err
	}
	if err := tx.Commit(ctx); err != nil {
		return zero, err
	}
	return result, nil
}

func UUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func FromUUID(id pgtype.UUID) uuid.UUID {
	return uuid.UUID(id.Bytes)
}
