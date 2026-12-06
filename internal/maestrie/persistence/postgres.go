package persistence

import (
    "context"
    "database/sql"
    "encoding/json"
    "fmt"
    "strings"

    "quintaedizione.api/internal/maestrie"
)

type postgresRepository struct {
    db *sql.DB
}

func NewPostgresRepository(db *sql.DB) maestrie.Repository {
    return &postgresRepository{db: db}
}

// ---------------------------------------------------------------------------
// FindAll
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindAll(ctx context.Context, filtri maestrie.FiltriBG) ([]maestrie.Maestria, int, error) {
    conditions := []string{}
    args := []interface{}{}
    argIdx := 1

    if filtri.Nome != nil && *filtri.Nome != "" {
        conditions = append(conditions, fmt.Sprintf("LOWER(m.nome) LIKE LOWER($%d)", argIdx))
        args = append(args, "%"+*filtri.Nome+"%")
        argIdx++
    }

    if filtri.Arma != nil && *filtri.Arma != "" {
        conditions = append(conditions, fmt.Sprintf(
            "EXISTS (SELECT 1 FROM maestrie_armi ma WHERE ma.id_maestria = m.id AND ma.id_arma = $%d)",
            argIdx))
        args = append(args, *filtri.Arma)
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
            fmt.Sprintf("m.doc_riferimento IN (%s)", strings.Join(placeholders, ",")))
    }

    where := ""
    if len(conditions) > 0 {
        where = "WHERE " + strings.Join(conditions, " AND ")
    }

    order := "m.nome ASC"
    if filtri.Sort != nil && *filtri.Sort == "desc" {
        order = "m.nome DESC"
    }

    // Count totale
    countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM maestrie m %s`, where)
    var totale int
    if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale); err != nil {
        return nil, 0, fmt.Errorf("FindAll count: %w", err)
    }

    // Query principale
    query := fmt.Sprintf(`
        SELECT
            m.id,
            m.nome,
            m.descrizione,
            m.doc_riferimento,
            m.effetto
        FROM maestrie m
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

    var lista []maestrie.Maestria
    for rows.Next() {
        m, err := r.scanMaestria(rows)
        if err != nil {
            return nil, 0, err
        }

        if err := r.loadArmi(ctx, m); err != nil {
            return nil, 0, err
        }

        lista = append(lista, *m)
    }

    return lista, totale, nil
}

// ---------------------------------------------------------------------------
// FindByID
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindByID(ctx context.Context, id string) (*maestrie.Maestria, error) {
    query := `
        SELECT
            m.id,
            m.nome,
            m.descrizione,
            m.doc_riferimento,
            m.effetto
        FROM maestrie m
        WHERE m.id = $1
    `

    row := r.db.QueryRowContext(ctx, query, id)
    m, err := r.scanMaestria(row)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    if err != nil {
        return nil, fmt.Errorf("FindByID: %w", err)
    }

    if err := r.loadArmi(ctx, m); err != nil {
        return nil, err
    }

    return m, nil
}

// ---------------------------------------------------------------------------
// Helper: scan
// ---------------------------------------------------------------------------

type scanner interface {
    Scan(dest ...interface{}) error
}

func (r *postgresRepository) scanMaestria(s scanner) (*maestrie.Maestria, error) {
    var m maestrie.Maestria
    var effettoJSON []byte

    err := s.Scan(
        &m.ID,
        &m.Nome,
        &m.Descrizione,
        &m.DocumentazioneRiferimento,
        &effettoJSON,
    )
    if err != nil {
        return nil, err
    }

   if effettoJSON != nil {
    if err := json.Unmarshal(effettoJSON, &m.Effetto); err != nil {
        return nil, fmt.Errorf("scanMaestria effetto: %w", err)
		}
	}

    return &m, nil
}

// ---------------------------------------------------------------------------
// Helper: carica armi associate
// ---------------------------------------------------------------------------

func (r *postgresRepository) loadArmi(ctx context.Context, m *maestrie.Maestria) error {
    rows, err := r.db.QueryContext(ctx,
        `SELECT id_arma FROM maestrie_armi WHERE id_maestria = $1 ORDER BY id`,
        m.ID)
    if err != nil {
        return fmt.Errorf("loadArmi: %w", err)
    }
    defer rows.Close()

    for rows.Next() {
        var ref maestrie.ArmaRef
        if err := rows.Scan(&ref.IDArma); err != nil {
            return err
        }
        m.Armi = append(m.Armi, ref)
    }

    if m.Armi == nil {
        m.Armi = []maestrie.ArmaRef{}
    }

    return nil
}