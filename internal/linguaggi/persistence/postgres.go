package persistence

import (
    "context"
    "database/sql"
    "fmt"
    "strings"

    "quintaedizione.api/internal/linguaggi"
)

type postgresRepository struct {
    db *sql.DB
}

func NewPostgresRepository(db *sql.DB) linguaggi.Repository {
    return &postgresRepository{db: db}
}

// ---------------------------------------------------------------------------
// FindAll
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindAll(ctx context.Context, filtri linguaggi.FiltriBG) ([]linguaggi.Linguaggio, int, error) {
    conditions := []string{}
    args := []interface{}{}
    argIdx := 1

    if filtri.Nome != nil && *filtri.Nome != "" {
        conditions = append(conditions, fmt.Sprintf("LOWER(m.nome) LIKE LOWER($%d)", argIdx))
        args = append(args, "%"+*filtri.Nome+"%")
        argIdx++
    }

    if filtri.SpecieAssociata != nil && *filtri.SpecieAssociata != "" {
        conditions = append(conditions, fmt.Sprintf(
            "EXISTS (SELECT 1 FROM linguaggi_specie ma WHERE ma.id_linguaggio = m.id AND ma.id_specie = $%d)",
            argIdx))
        args = append(args, *filtri.SpecieAssociata)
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
    countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM linguaggi m %s`, where)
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
            m.tipo,
            m.doc_riferimento
        FROM linguaggi m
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

    var lista []linguaggi.Linguaggio
    for rows.Next() {
        m, err := r.scanLinguaggio(rows)
        if err != nil {
            return nil, 0, err
        }

        if err := r.loadSpecie(ctx, m); err != nil {
            return nil, 0, err
        }

        lista = append(lista, *m)
    }

    return lista, totale, nil
}

// ---------------------------------------------------------------------------
// FindByID
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindByID(ctx context.Context, id string) (*linguaggi.Linguaggio, error) {
    query := `
        SELECT
            m.id,
            m.nome,
            m.descrizione,
            m.tipo,
            m.doc_riferimento
        FROM linguaggi m
        WHERE m.id = $1
    `

    row := r.db.QueryRowContext(ctx, query, id)
    m, err := r.scanLinguaggio(row)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    if err != nil {
        return nil, fmt.Errorf("FindByID: %w", err)
    }

    if err := r.loadSpecie(ctx, m); err != nil {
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

func (r *postgresRepository) scanLinguaggio(s scanner) (*linguaggi.Linguaggio, error) {
    var m linguaggi.Linguaggio
    var tipo sql.NullString

    err := s.Scan(
        &m.ID,
        &m.Nome,
        &m.Descrizione,
        &tipo,
        &m.DocumentazioneRiferimento,
    )
    if err != nil {
        return nil, err
    }
    if tipo.Valid && tipo.String != "" {
        m.Tipo = &tipo.String
    }

    return &m, nil
}

// ---------------------------------------------------------------------------
// Helper: carica specie associate
// ---------------------------------------------------------------------------

func (r *postgresRepository) loadSpecie(ctx context.Context, m *linguaggi.Linguaggio) error {
    rows, err := r.db.QueryContext(ctx,
        `SELECT id_specie FROM linguaggi_specie WHERE id_linguaggio = $1 ORDER BY id`,
        m.ID)
    if err != nil {
        return fmt.Errorf("loadSpecie: %w", err)
    }
    defer rows.Close()

    for rows.Next() {
        var ref linguaggi.SpecieRef
        if err := rows.Scan(&ref.IDSpecie); err != nil {
            return err
        }
        m.SpecieAssociate = append(m.SpecieAssociate, ref)
    }

    if m.SpecieAssociate == nil {
        m.SpecieAssociate = []linguaggi.SpecieRef{}
    }

    return nil
}