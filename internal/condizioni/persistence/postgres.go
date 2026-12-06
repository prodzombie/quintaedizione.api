package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"quintaedizione.api/internal/condizioni"
	"quintaedizione.api/internal/common/effetti"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) condizioni.Repository {
	return &postgresRepository{db: db}
}

// ---------------------------------------------------------------------------
// FindAll
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindAll(ctx context.Context, filtri condizioni.FiltriBG) ([]condizioni.Condizione, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1
	
	if filtri.Nome != nil && *filtri.Nome != "" {
		conditions = append(conditions,
			fmt.Sprintf("LOWER(c.tipo_di_condizione) LIKE LOWER($%d)", argIdx))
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

	order := "c.tipo_di_condizione ASC"
	if filtri.Sort != nil && *filtri.Sort == "desc" {
		order = "c.tipo_di_condizione DESC"
	}

	// Count totale
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM condizioni c %s`, where)
	var totale int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("FindAll count: %w", err)
	}

	// Query principale
	query := fmt.Sprintf(`
		SELECT
			c.id,
			c.categoria,
			c.tipo_di_condizione,
			c.descrizione,
			c.doc_riferimento,
			c.effetto
		FROM condizioni c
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

	var lista []condizioni.Condizione
	for rows.Next() {
		c, err := r.scanCondizione(rows)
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

func (r *postgresRepository) FindByID(ctx context.Context, id string) (*condizioni.Condizione, error) {
	query := `
		SELECT
			c.id,
			c.categoria,
			c.tipo_di_condizione,
			c.descrizione,
			c.doc_riferimento,
			c.effetto
		FROM condizioni c
		WHERE c.id = $1
	`

	row := r.db.QueryRowContext(ctx, query, id)
	c, err := r.scanCondizione(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindByID: %w", err)
	}

	return c, nil
}

// ---------------------------------------------------------------------------
// Helper: scan
// ---------------------------------------------------------------------------

type scanner interface {
	Scan(dest ...interface{}) error
}

func (r *postgresRepository) scanCondizione(s scanner) (*condizioni.Condizione, error) {
    var c condizioni.Condizione
    var effetto effetti.EffettoJSONB // ← usa il wrapper JSONB

    err := s.Scan(
        &c.ID,
        &c.Nome.Categoria,
        &c.Nome.TipoDiCondizione,
        &c.Descrizione,
        &c.DocumentazioneRiferimento,
        &effetto, // ← Scan diretto, nessun unmarshal manuale
    )
    if err != nil {
        return nil, err
    }


    c.Effetto = []effetti.Effetto(effetto) // ← cast diretto

    return &c, nil
}