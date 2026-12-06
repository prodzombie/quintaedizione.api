package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"quintaedizione.api/internal/specie"
	"quintaedizione.api/internal/common/tratto"
	"quintaedizione.api/internal/common"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) specie.Repository {
	return &postgresRepository{db: db}
}

// ---------------------------------------------------------------------------
// FindAll
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindAll(ctx context.Context, filtri specie.FiltriSpecie) ([]specie.Specie, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if filtri.Nome != nil && *filtri.Nome != "" {
		conditions = append(conditions,
			fmt.Sprintf("LOWER(s.nome) LIKE LOWER($%d)", argIdx))
		args = append(args, "%"+*filtri.Nome+"%")
		argIdx++
	}

	if filtri.Taglia != nil && *filtri.Taglia != "" {
		conditions = append(conditions,
			fmt.Sprintf("s.taglia = $%d", argIdx))
		args = append(args, *filtri.Taglia)
		argIdx++
	}

	if filtri.Tipo != nil && *filtri.Tipo != "" {
		conditions = append(conditions,
			fmt.Sprintf("LOWER(s.tipo) LIKE LOWER($%d)", argIdx))
		args = append(args, "%"+*filtri.Tipo+"%")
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
			fmt.Sprintf("s.doc_riferimento IN (%s)",
				strings.Join(placeholders, ",")))
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	order := "s.nome ASC"
	if filtri.Sort != nil && *filtri.Sort == "desc" {
		order = "s.nome DESC"
	}

	// Count totale
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM specie s %s`, where)
	var totale int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("FindAll count: %w", err)
	}

	// Query principale
	query := fmt.Sprintf(`
		SELECT
			s.id,
			s.nome,
			s.tipo,
			s.taglia,
			s.dettaglio_taglia,
			s.descrizione,
			s.doc_riferimento
		FROM specie s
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

	var lista []specie.Specie
	for rows.Next() {
		sp, err := r.scanSpecie(rows)
		if err != nil {
			return nil, 0, err
		}

		if err := r.loadRelazioni(ctx, sp); err != nil {
			return nil, 0, err
		}

		lista = append(lista, *sp)
	}

	return lista, totale, nil
}

// ---------------------------------------------------------------------------
// FindByID
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindByID(ctx context.Context, id string) (*specie.Specie, error) {
	query := `
		SELECT
			s.id,
			s.nome,
			s.tipo,
			s.taglia,
			s.dettaglio_taglia,
			s.descrizione,
			s.doc_riferimento
		FROM specie s
		WHERE s.id = $1
	`

	row := r.db.QueryRowContext(ctx, query, id)
	
	sp, err := r.scanSpecie(row)
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindByID: %w", err)
	}

	if err := r.loadRelazioni(ctx, sp); err != nil {
		return nil, err
	}

	return sp, nil
}

// ---------------------------------------------------------------------------
// Helper: scan
// ---------------------------------------------------------------------------

type scanner interface {
	Scan(dest ...interface{}) error
}

func (r *postgresRepository) scanSpecie(s scanner) (*specie.Specie, error) {
	var sp specie.Specie
	var dettaglioTaglia, descrizione sql.NullString

	err := s.Scan(
		&sp.ID,
		&sp.Nome,
		&sp.Tipo,
		&sp.Taglia,
		&dettaglioTaglia,
		&descrizione,
		&sp.DocumentazioneRiferimento,
	)
	if err != nil {
		return nil, err
	}

	if dettaglioTaglia.Valid {
		sp.DettaglioTaglia = &dettaglioTaglia.String
	}
	if descrizione.Valid {
		sp.Descrizione = &descrizione.String
	}

	return &sp, nil
}

// ---------------------------------------------------------------------------
// Helper: carica tutte le relazioni
// ---------------------------------------------------------------------------

func (r *postgresRepository) loadRelazioni(ctx context.Context, sp *specie.Specie) error {
	var err error

	// Velocità
	sp.Velocità, err = r.loadVelocita(ctx, sp.ID)
	if err != nil {
		return err
	}

	// Lingue
	sp.Lingua, err = r.loadLingue(ctx, sp.ID)
	if err != nil {
		return err
	}

	// Lignaggi (senza tratti)
	sp.Lignaggio, err = r.loadLignaggi(ctx, sp.ID)
	if err != nil {
		return err
	}

	// Tratti della specie (id_lignaggio IS NULL)
	sp.Tratti, err = r.loadTratti(ctx, sp.ID, nil)
	if err != nil {
		return err
	}

	// Tratti di ciascun lignaggio
	for i := range sp.Lignaggio {
		sp.Lignaggio[i].Tratti, err = r.loadTratti(ctx, sp.ID, &sp.Lignaggio[i].ID)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *postgresRepository) loadVelocita(ctx context.Context, idSpecie string) ([]common.Velocita, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT tipo, valore, unita_di_misura
		FROM specie_velocita
		WHERE id_specie = $1
		ORDER BY id
	`, idSpecie)
	if err != nil {
		return nil, fmt.Errorf("loadVelocita: %w", err)
	}
	defer rows.Close()

	var result []common.Velocita
	for rows.Next() {
		var v common.Velocita
		if err := rows.Scan(&v.Tipo, &v.Valore, &v.UnitaDiMisura); err != nil {
			return nil, err
		}
		result = append(result, v)
	}

	if result == nil {
		result = []common.Velocita{}
	}

	return result, nil
}

func (r *postgresRepository) loadLingue(ctx context.Context, idSpecie string) ([]specie.LinguaRef, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id_lingua
		FROM specie_lingue
		WHERE id_specie = $1
		ORDER BY id
	`, idSpecie)
	if err != nil {
		return nil, fmt.Errorf("loadLingue: %w", err)
	}
	defer rows.Close()

	var result []specie.LinguaRef
	for rows.Next() {
		var l specie.LinguaRef
		if err := rows.Scan(&l.IDLingua); err != nil {
			return nil, err
		}
		result = append(result, l)
	}

	if result == nil {
		result = []specie.LinguaRef{}
	}

	return result, nil
}

func (r *postgresRepository) loadLignaggi(ctx context.Context, idSpecie string) ([]specie.Lignaggio, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, nome, descrizione
		FROM specie_lignaggi
		WHERE id_specie = $1
		ORDER BY id
	`, idSpecie)
	if err != nil {
		return nil, fmt.Errorf("loadLignaggi: %w", err)
	}
	defer rows.Close()

	var result []specie.Lignaggio
	for rows.Next() {
		var l specie.Lignaggio
		var descrizione sql.NullString
		if err := rows.Scan(&l.ID, &l.Nome, &descrizione); err != nil {
			return nil, err
		}
		if descrizione.Valid {
			l.Descrizione = &descrizione.String
		}
		l.Tratti = []tratto.Tratto{}
		result = append(result, l)
	}

	if result == nil {
		result = []specie.Lignaggio{}
	}

	return result, nil
}

func (r *postgresRepository) loadTratti(ctx context.Context, idSpecie string, idLignaggio *string) ([]tratto.Tratto, error) {
    var query string
    var args []interface{}

    if idLignaggio == nil {
        query = fmt.Sprintf(`
            SELECT %s FROM tratti
            WHERE owner_type = 'Specie' AND owner_id = $1 AND id_lignaggio IS NULL
            ORDER BY id
        `, tratto.TrattoSelectColumns) // ← usa la costante condivisa
        args = []interface{}{idSpecie}
    } else {
        query = fmt.Sprintf(`
            SELECT %s FROM tratti
            WHERE owner_type = 'Specie' AND owner_id = $1 AND id_lignaggio = $2
            ORDER BY id
        `, tratto.TrattoSelectColumns)
        args = []interface{}{idSpecie, *idLignaggio}
    }

    rows, err := r.db.QueryContext(ctx, query, args...)
    if err != nil {
        return nil, fmt.Errorf("loadTratti: %w", err)
    }
    defer rows.Close()

    var result []tratto.Tratto
    for rows.Next() {
        row, err := tratto.ScanTrattoRow(rows) // ← helper condiviso
        if err != nil {
            return nil, err
        }
        t, err := row.ToTratto() // ← conversione tipizzata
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