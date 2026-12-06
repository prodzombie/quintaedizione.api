package pyseed

import (
	"context"
	"database/sql"
	"fmt"
	"os"
)

// SQLLoader esegue un file SQL (potenzialmente multi-statement) contro il database.
type SQLLoader interface {
	LoadFile(ctx context.Context, path string) error
}

type postgresSQLLoader struct {
	db *sql.DB
}

// NewPostgresSQLLoader crea uno SQLLoader basato su database/sql.
//
// Il file viene eseguito con un'unica ExecContext senza parametri: lib/pq usa
// in questo caso il simple query protocol, che supporta più statement
// separati da ';' in una sola chiamata (come farebbe "psql -f"), evitando
// una dipendenza runtime dal binario psql.
func NewPostgresSQLLoader(db *sql.DB) SQLLoader {
	return &postgresSQLLoader{db: db}
}

func (l *postgresSQLLoader) LoadFile(ctx context.Context, path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("LoadFile ReadFile %s: %w", path, err)
	}

	if _, err := l.db.ExecContext(ctx, string(content)); err != nil {
		return fmt.Errorf("LoadFile ExecContext %s: %w", path, err)
	}
	return nil
}
