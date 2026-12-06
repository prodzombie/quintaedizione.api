package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"quintaedizione.api/internal/habitat"
)

type postgresRepository struct{ db *sql.DB }

func NewPostgresRepository(db *sql.DB) habitat.Repository { return &postgresRepository{db: db} }

const colonne = `id, nome, descrizione, documentazione_di_riferimento, piano_di_esistenza, profilo`

func scan(s interface{ Scan(...any) error }) (habitat.Habitat, error) {
	var h habitat.Habitat
	var piano sql.NullString
	var profilo []byte
	if err := s.Scan(&h.ID, &h.Nome, &h.Descrizione, &h.DocumentazioneRiferimento, &piano, &profilo); err != nil {
		return h, err
	}
	if piano.Valid && piano.String != "" {
		h.PianoDiEsistenza = &piano.String
	}
	if len(profilo) > 0 && string(profilo) != "{}" {
		var p habitat.Profilo
		if err := json.Unmarshal(profilo, &p); err != nil {
			return h, fmt.Errorf("profilo di %s: %w", h.ID, err)
		}
		h.Profilo = &p
	}
	return h, nil
}

func (r *postgresRepository) Elenca(ctx context.Context, f habitat.Filtri) ([]habitat.Habitat, int, error) {
	filtro := `WHERE ($1 = '' OR nome ILIKE '%' || $1 || '%')`
	var totale int
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM habitat `+filtro, f.Nome).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("habitat.Elenca: %w", err)
	}
	// «Qualsiasi» in fondo, gli altri per nome
	rows, err := r.db.QueryContext(ctx, `SELECT `+colonne+` FROM habitat `+filtro+
		` ORDER BY (id = 'habitat-qualsiasi'), nome LIMIT $2 OFFSET $3`, f.Nome, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("habitat.Elenca: %w", err)
	}
	defer rows.Close()
	var out []habitat.Habitat
	for rows.Next() {
		h, err := scan(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("habitat.Elenca: %w", err)
		}
		out = append(out, h)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("habitat.Elenca: %w", err)
	}
	return out, totale, nil
}

func (r *postgresRepository) Leggi(ctx context.Context, id string) (*habitat.Habitat, error) {
	h, err := scan(r.db.QueryRowContext(ctx, `SELECT `+colonne+` FROM habitat WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("habitat.Leggi: %w", err)
	}
	return &h, nil
}
