package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"quintaedizione.api/internal/talenti"
	"quintaedizione.api/internal/common/tratto"
	"quintaedizione.api/internal/common"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) talenti.Repository {
	return &postgresRepository{db: db}
}

// ---------------------------------------------------------------------------
// FindAll
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindAll(ctx context.Context, filtri talenti.FiltriTalenti) ([]talenti.Talento, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if filtri.Nome != nil && *filtri.Nome != "" {
		conditions = append(conditions,
			fmt.Sprintf("LOWER(t.nome) LIKE LOWER($%d)", argIdx))
		args = append(args, "%"+*filtri.Nome+"%")
		argIdx++
	}

	if filtri.Categoria != nil && *filtri.Categoria != "" {
		conditions = append(conditions,
			fmt.Sprintf("t.categoria = $%d", argIdx))
		args = append(args, *filtri.Categoria)
		argIdx++
	}

	if filtri.Ripetibile != nil {
		conditions = append(conditions,
			fmt.Sprintf("t.ripetibile = $%d", argIdx))
		args = append(args, *filtri.Ripetibile)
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
			fmt.Sprintf("t.doc_riferimento IN (%s)",
				strings.Join(placeholders, ",")))
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	order := "t.nome ASC"
	if filtri.Sort != nil && *filtri.Sort == "desc" {
		order = "t.nome DESC"
	}

	// Count totale
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM talenti t %s`, where)
	var totale int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("FindAll count: %w", err)
	}

	// Query principale
	query := fmt.Sprintf(`
		SELECT
			t.id,
			t.nome,
			t.descrizione,
			t.doc_riferimento,
			t.categoria,
			t.sotto_categoria,
			t.ripetibile,
			t.prerequisiti
		FROM talenti t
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

	var lista []talenti.Talento
	for rows.Next() {
		t, err := r.scanTalento(rows)
		if err != nil {
			return nil, 0, err
		}

		benefici, err := r.loadBenefici(ctx, t.ID)
	
		if err != nil {
			return nil,0, err
		}
	
		t.Benefici = []tratto.Tratto(benefici)

		lista = append(lista, *t)
	}

	return lista, totale, nil
}

// ---------------------------------------------------------------------------
// FindByID
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindByID(ctx context.Context, id string) (*talenti.Talento, error) {
	
	query := `
		SELECT
			t.id,
			t.nome,
			t.descrizione,
			t.doc_riferimento,
			t.categoria,
			t.sotto_categoria,
			t.ripetibile,
			t.prerequisiti
		FROM talenti t
		WHERE t.id = $1
	`

	row := r.db.QueryRowContext(ctx, query, id)
	t, err := r.scanTalento(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindByID: %w", err)
	}
	
	benefici, err := r.loadBenefici(ctx, t.ID)
	
	if err != nil {
		return nil, err
	}
	
	t.Benefici = []tratto.Tratto(benefici)

	return t, nil
}

// ---------------------------------------------------------------------------
// Helper: scan
// ---------------------------------------------------------------------------

type scanner interface {
	Scan(dest ...interface{}) error
}

func (r *postgresRepository) scanTalento(s scanner) (*talenti.Talento, error) {
	var t talenti.Talento
	var sottoCategoria sql.NullString
	var prerequisiti common.StringSliceJSONB

	err := s.Scan(
		&t.ID,
		&t.Nome,
		&t.Descrizione,
		&t.DocumentazioneRiferimento,
		&t.Categoria,
		&sottoCategoria,
		&t.Ripetibile,
		&prerequisiti,
	)
	if err != nil {
		return nil, err
	}

	if sottoCategoria.Valid {
		t.SottoCategoria = &sottoCategoria.String
	}

	t.Prerequisiti = []string(prerequisiti)

	// Normalizza slice nil → array vuoto
	if t.Prerequisiti == nil {
		t.Prerequisiti = []string{}
	}

	return &t, nil
}

// ---------------------------------------------------------------------------
// Helper: carica benefici
// ---------------------------------------------------------------------------

// loadBenefici — stessa logica di specie
func (r *postgresRepository) loadBenefici(ctx context.Context, idTalento string) ([]tratto.Tratto, error) {
    query := fmt.Sprintf(`
        SELECT %s FROM tratti
        WHERE owner_type = 'Talento' AND owner_id = $1
        ORDER BY id
    `, tratto.TrattoSelectColumns)

    rows, err := r.db.QueryContext(ctx, query, idTalento)
    if err != nil {
        return nil, fmt.Errorf("loadBenefici: %w", err)
    }
    defer rows.Close()

    var result []tratto.Tratto
    for rows.Next() {
        row, err := tratto.ScanTrattoRow(rows)
        if err != nil {
            return nil, err
        }
        t, err := row.ToTratto()
        if err != nil {
            return nil, err
        }
        result = append(result, *t)
    }

    if result == nil {
        result = []tratto.Tratto{}
    }
    return result, nil
}