package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/cenkalti/backoff/v4"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/tracelog"
)

type DBTX interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error)
	Ping(ctx context.Context) error
	Close()
	BaseDBTX
}

type BaseDBTX interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row

	CopyFrom(
		ctx context.Context,
		tableName pgx.Identifier,
		columnNames []string,
		rowSrc pgx.CopyFromSource,
	) (int64, error)

	SendBatch(context.Context, *pgx.Batch) pgx.BatchResults
}

type Postgres struct {
	Db DBTX
}

func New(db DBTX) *Postgres {
	return &Postgres{
		Db: db,
	}
}

func NewPool(cfg *PostgresOptions) (*pgxpool.Pool, error) {
	pgxconfig, err := pgxpool.ParseConfig(GetDbUrl(cfg))
	if err != nil {
		return nil, fmt.Errorf("unable to parse pgxpool config: %w", err)
	}

	pgxconfig.ConnConfig.Tracer = &tracelog.TraceLog{
		Logger:   NewLogger(slog.Default(), GetShouldOmitArgs()),
		LogLevel: GetDatabaseLogLevel(),
	}

	if cfg.MaxOpenConnections == 0 {
		// pgx MaxCons must be > 0, see https://github.com/jackc/puddle/blob/c5402ce53663d3c6481ea83c2912c339aeb94adc/pool.go#L160
		// so unlimited is just max int
		pgxconfig.MaxConns = math.MaxInt32
	} else {
		pgxconfig.MaxConns = int32(cfg.MaxOpenConnections)
	}

	pgxconfig.MaxConnLifetime = 15 * 60 * time.Second

	pool, err := createPool(context.Background(), pgxconfig)
	if err != nil {
		return nil, err
	}
	return pool, nil
}

func NewFromConfig(cfg *PostgresOptions) (*Postgres, error) {
	pool, err := NewPool(cfg)
	if err != nil {
		return nil, err
	}
	return New(pool), nil
}

func (d *Postgres) WithTx(ctx context.Context, opts *pgx.TxOptions, fn func(tx pgx.Tx) error) error {
	tx, err := d.getTx(ctx, opts)
	if err != nil {
		return err
	}

	err = fn(tx)
	if err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("tx err: %w, rb err: %w", err, rbErr)
		}
		return err
	}
	return tx.Commit(ctx)
}

func (d *Postgres) getTx(
	ctx context.Context,
	opts *pgx.TxOptions,
) (pgx.Tx, error) {
	if opts == nil {
		return d.Db.Begin(ctx)
	}
	return d.Db.BeginTx(ctx, *opts)
}

func (d *Postgres) Close() {
	d.Db.Close()
}

type PgxRollbackInterface interface {
	Rollback(context.Context) error
}

// Only logs if error is not ErrTxClosed
func HandlePgxRollback(ctx context.Context, tx PgxRollbackInterface, logger *slog.Logger) {
	if err := tx.Rollback(ctx); err != nil && !isTxDone(err) {
		logger.ErrorContext(ctx, err.Error())
	}
}

func createPool(ctx context.Context, config *pgxpool.Config) (*pgxpool.Pool, error) {
	// Context with timeout for creating the pools
	initCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Create pool
	pool, err := pgxpool.NewWithConfig(initCtx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create write pool: %w", err)
	}

	// Set up retry policy for pinging pools
	retryPolicy := backoff.NewExponentialBackOff()
	retryPolicy.MaxElapsedTime = 1 * time.Minute

	// Attempt to ping both pools to confirm connectivity
	err = backoff.Retry(func() error {
		pingCtx, pingCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer pingCancel()

		if err := pool.Ping(pingCtx); err != nil {
			return fmt.Errorf("write pool ping failed: %w", err)
		}
		return nil
	}, retryPolicy)

	// Handle errors from pinging
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("pinging pools failed: %w", err)
	}

	return pool, nil
}
