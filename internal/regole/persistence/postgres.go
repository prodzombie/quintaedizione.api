package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"quintaedizione.api/internal/regole"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) regole.Repository {
	return &postgresRepository{db: db}
}

// ---------------------------------------------------------------------------
// FindAll
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindAll(ctx context.Context, filtri regole.FiltriBG) ([]regole.Regola, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if filtri.Nome != nil && *filtri.Nome != "" {
		conditions = append(conditions,
			fmt.Sprintf("LOWER(c.nome) LIKE LOWER($%d)", argIdx))
		args = append(args, "%"+*filtri.Nome+"%")
		argIdx++
	}

	if len(filtri.DocumentazioneRiferimento) > 0 {
		placeholders := []string{}
		for _, doc := range filtri.DocumentazioneRiferimento {
			placeholders = append(placeholders, fmt.Sprintf("$%d", argIdx))
			args = append(args, doc)
			argIdx++
		}
		conditions = append(conditions,
			fmt.Sprintf("c.doc_riferimento IN (%s)",
				strings.Join(placeholders, ",")))
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	order := "c.nome ASC"
	if filtri.Sort != nil && *filtri.Sort == "desc" {
		order = "c.nome DESC"
	}

	// Count totale
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM regole c %s`, where)
	var totale int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("FindAll count: %w", err)
	}

	// Query principale
	query := fmt.Sprintf(`
		SELECT
			c.id,
			c.nome,
			c.descrizione,
			c.doc_riferimento,
			c.tabelle
		FROM regole c
		%s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, where, order, argIdx, argIdx+1)

	args = append(args, filtri.Limit, filtri.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("FindAll query: %w", err)
	}
	defer rows.Close()

	var lista []regole.Regola
	for rows.Next() {
		c, err := r.scanRegola(rows)
		if err != nil {
			return nil, 0, err
		}

		// Carica sottopunti
		c.Sottopunti, err = r.loadSottopunti(ctx, c.ID)

		if err != nil {
			return nil, 0, err
		}

		lista = append(lista, *c)
	}

	return lista, totale, nil
}

// ---------------------------------------------------------------------------
// FindByID
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindByID(ctx context.Context, id string) (*regole.Regola, error) {
	query := `
		SELECT
			c.id,
			c.nome,
			c.descrizione,
			c.doc_riferimento,
			c.tabelle
		FROM regole c
		WHERE c.id = $1
	`

	row := r.db.QueryRowContext(ctx, query, id)
	p, err := r.scanRegola(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindByID: %w", err)
	}

	p.Sottopunti, err = r.loadSottopunti(ctx, p.ID)

	if err != nil {
		return nil, err
	}

	return p, nil
}

// ---------------------------------------------------------------------------
// Helper: scan
// ---------------------------------------------------------------------------

type scanner interface {
	Scan(dest ...interface{}) error
}

func (r *postgresRepository) scanRegola(s scanner) (*regole.Regola, error) {
	var c regole.Regola
	var tabelleJSON []byte

	err := s.Scan(
		&c.ID,
		&c.Nome,
		&c.Descrizione,
		&c.DocumentazioneRiferimento,
		&tabelleJSON,
	)
	if err != nil {
		return nil, err
	}

	if tabelleJSON != nil {
		if err := json.Unmarshal(tabelleJSON, &c.Tabelle); err != nil {
			return nil, fmt.Errorf("scanRegola tabelle: %w", err)
		}
	}

	return &c, nil
}

// ---------------------------------------------------------------------------
// Helper: carica sottopunti
// ---------------------------------------------------------------------------
func (r *postgresRepository) loadSottopunti(ctx context.Context, idRegola string) ([]regole.Sottopunto, error) {
	rows, err := r.db.QueryContext(ctx, `
        SELECT p.nome, p.descrizione
        FROM regole_sottopunti p
        WHERE p.id_regola = $1 
        ORDER BY id`, idRegola)
	if err != nil {
		return nil, fmt.Errorf("loadSottopunti: %w", err)
	}
	defer rows.Close()

	var result []regole.Sottopunto
	for rows.Next() {
		var r regole.Sottopunto
		if err := rows.Scan(&r.Nome, &r.Descrizione); err != nil {
			return nil, err
		}
		result = append(result, r)
	}

	if result == nil {
		result = []regole.Sottopunto{}
	}

	return result, nil
}
