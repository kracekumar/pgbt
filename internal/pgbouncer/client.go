package pgbouncer

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Table represents a PgBouncer SHOW result set.
type Table struct {
	Columns []string
	Rows    []Row
}

// Row maps column names to their string values.
type Row map[string]string

// Client runs SHOW commands against PgBouncer.
type Client interface {
	Show(ctx context.Context, command string) (Table, error)
	Close() error
}

// PgxClient is a pgx-based implementation of Client.
type PgxClient struct {
	pool *pgxpool.Pool
}

// Config configures the pgx client.
type Config struct {
	DSN            string
	ConnectTimeout time.Duration
}

// NewPgxClient creates a pgx connection pool configured for PgBouncer.
// PgBouncer requires simple protocol, so it is enabled here.
func NewPgxClient(ctx context.Context, cfg Config) (*PgxClient, error) {
	pgxConfig, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, err
	}

	pgxConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	if cfg.ConnectTimeout > 0 {
		pgxConfig.ConnConfig.ConnectTimeout = cfg.ConnectTimeout
	}

	pool, err := pgxpool.NewWithConfig(ctx, pgxConfig)
	if err != nil {
		return nil, err
	}

	return &PgxClient{pool: pool}, nil
}

// Show executes a PgBouncer SHOW command and returns the result table.
func (c *PgxClient) Show(ctx context.Context, command string) (Table, error) {
	query := fmt.Sprintf("SHOW %s;", command)
	rows, err := c.pool.Query(ctx, query)
	if err != nil {
		return Table{}, err
	}
	defer rows.Close()

	columns := fieldNames(rows.FieldDescriptions())
	if len(columns) == 0 {
		return Table{Columns: columns, Rows: nil}, nil
	}

	results := make([]Row, 0)
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return Table{}, err
		}

		row := make(Row, len(columns))
		for idx, col := range columns {
			row[col] = formatValue(values[idx])
		}
		results = append(results, row)
	}

	if rows.Err() != nil {
		return Table{}, rows.Err()
	}

	return Table{Columns: columns, Rows: results}, nil
}

// Close closes the underlying pgx pool.
func (c *PgxClient) Close() error {
	c.pool.Close()
	return nil
}

// Ping verifies the connection to PgBouncer.
func (c *PgxClient) Ping(ctx context.Context) error {
	rows, err := c.pool.Query(ctx, "SHOW VERSION;")
	if err != nil {
		return err
	}
	rows.Close()
	return rows.Err()
}

func fieldNames(fields []pgconn.FieldDescription) []string {
	columns := make([]string, 0, len(fields))
	for _, field := range fields {
		columns = append(columns, string(field.Name))
	}
	return columns
}

func formatValue(value any) string {
	if value == nil {
		return "NULL"
	}

	switch v := value.(type) {
	case []byte:
		return string(v)
	default:
		return fmt.Sprint(v)
	}
}
