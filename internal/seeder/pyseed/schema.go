package pyseed

import (
	"context"
	"database/sql"
	"fmt"
)

// SchemaChecker verifica se lo schema del database è già stato creato.
type SchemaChecker interface {
	TablesExist(ctx context.Context) (bool, error)
}

type postgresSchemaChecker struct {
	db          *sql.DB
	markerTable string
}

// NewPostgresSchemaChecker verifica l'esistenza di markerTable (es. "incantesimi")
// come proxy per "lo schema è già stato creato".
func NewPostgresSchemaChecker(db *sql.DB, markerTable string) SchemaChecker {
	return &postgresSchemaChecker{db: db, markerTable: markerTable}
}

func (c *postgresSchemaChecker) TablesExist(ctx context.Context) (bool, error) {
	var regclass sql.NullString
	err := c.db.QueryRowContext(ctx,
		`SELECT to_regclass('public.' || $1)`, c.markerTable,
	).Scan(&regclass)
	if err != nil {
		return false, fmt.Errorf("TablesExist: %w", err)
	}
	return regclass.Valid, nil
}
