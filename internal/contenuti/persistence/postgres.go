package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"quintaedizione.api/internal/contenuti"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) contenuti.Repository {
	return &postgresRepository{db: db}
}

const colonne = `id, tipo, owner_type, owner_id, nome, stato, dati, nota_revisione,
	creato_il, aggiornato_il, richiesto_il, deciso_il`

type scanner interface {
	Scan(dest ...interface{}) error
}

func scan(s scanner) (contenuti.Contenuto, error) {
	var c contenuti.Contenuto
	var dati []byte
	var nota sql.NullString
	var richiesto, deciso sql.NullTime
	err := s.Scan(&c.ID, &c.Tipo, &c.OwnerType, &c.OwnerID, &c.Nome, &c.Stato, &dati, &nota,
		&c.CreatoIl, &c.AggiornatoIl, &richiesto, &deciso)
	if err != nil {
		return c, err
	}
	c.Dati = dati
	if nota.Valid {
		c.NotaRevisione = &nota.String
	}
	if richiesto.Valid {
		c.RichiestoIl = &richiesto.Time
	}
	if deciso.Valid {
		c.DecisoIl = &deciso.Time
	}
	return c, nil
}

func (r *postgresRepository) Inserisci(ctx context.Context, c contenuti.Contenuto) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO contenuti_utente (id, tipo, owner_type, owner_id, nome, stato, dati, creato_il, aggiornato_il)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8, $9)`,
		c.ID, c.Tipo, c.OwnerType, c.OwnerID, c.Nome, c.Stato, string(c.Dati), c.CreatoIl, c.AggiornatoIl)
	if err != nil {
		return fmt.Errorf("contenuti.Inserisci: %w", err)
	}
	return nil
}

func (r *postgresRepository) Trova(ctx context.Context, id string) (*contenuti.Contenuto, error) {
	c, err := scan(r.db.QueryRowContext(ctx, "SELECT "+colonne+" FROM contenuti_utente WHERE id = $1", id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("contenuti.Trova: %w", err)
	}
	return &c, nil
}

func (r *postgresRepository) Aggiorna(ctx context.Context, c contenuti.Contenuto, decisoDa string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE contenuti_utente
		   SET nome = $2, stato = $3, dati = $4::jsonb, nota_revisione = $5, aggiornato_il = $6,
		       richiesto_il = $7, deciso_il = $8, deciso_da = NULLIF($9, '')
		 WHERE id = $1`,
		c.ID, c.Nome, c.Stato, string(c.Dati), c.NotaRevisione, c.AggiornatoIl, c.RichiestoIl, c.DecisoIl, decisoDa)
	if err != nil {
		return fmt.Errorf("contenuti.Aggiorna: %w", err)
	}
	return nil
}

func (r *postgresRepository) Elimina(ctx context.Context, id string) error {
	if _, err := r.db.ExecContext(ctx, "DELETE FROM contenuti_utente WHERE id = $1", id); err != nil {
		return fmt.Errorf("contenuti.Elimina: %w", err)
	}
	return nil
}

func (r *postgresRepository) ContaDi(ctx context.Context, ownerType, ownerID string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT count(*) FROM contenuti_utente WHERE owner_type = $1 AND owner_id = $2", ownerType, ownerID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("contenuti.ContaDi: %w", err)
	}
	return n, nil
}

// Elenca: l'ambito decide quali contenuti chi chiama può vedere (il Service
// ha già verificato che "in-attesa" sia chiesto da un amministratore).
func (r *postgresRepository) Elenca(ctx context.Context, chi contenuti.Chiamante, f contenuti.Filtri) ([]contenuti.Contenuto, int, error) {
	args := []interface{}{chi.OwnerType, chi.OwnerID}
	mio := "(owner_type = $1 AND owner_id = $2)"
	var condizioni []string
	switch f.Ambito {
	case contenuti.AmbitoMiei:
		condizioni = append(condizioni, mio)
	case contenuti.AmbitoPubblici:
		condizioni = append(condizioni, "stato = 'pubblico'", "($1::text IS NOT NULL AND $2::text IS NOT NULL)")
	case contenuti.AmbitoInAttesa:
		condizioni = append(condizioni, "stato = 'in attesa'", "($1::text IS NOT NULL AND $2::text IS NOT NULL)")
	default:
		condizioni = append(condizioni, "("+mio+" OR stato = 'pubblico')")
	}
	if f.Tipo != "" {
		args = append(args, f.Tipo)
		condizioni = append(condizioni, fmt.Sprintf("tipo = $%d", len(args)))
	}
	if f.Nome != "" {
		testo := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Nome)
		args = append(args, "%"+testo+"%")
		condizioni = append(condizioni, fmt.Sprintf(`nome ILIKE $%d ESCAPE '\'`, len(args)))
	}
	if f.ClasseAssociata != "" {
		args = append(args, f.ClasseAssociata)
		condizioni = append(condizioni, fmt.Sprintf("dati->>'id-classe-associata' = $%d", len(args)))
	}
	// il ruolo di un personaggio: giocatore anche quando manca
	if f.Ruolo != "" {
		args = append(args, f.Ruolo)
		condizioni = append(condizioni, fmt.Sprintf("COALESCE(dati->>'ruolo', 'giocatore') = $%d", len(args)))
	}
	dove := " WHERE " + strings.Join(condizioni, " AND ")

	var totale int
	if err := r.db.QueryRowContext(ctx, "SELECT count(*) FROM contenuti_utente"+dove, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("contenuti.Elenca conteggio: %w", err)
	}
	args = append(args, f.Limit, f.Offset)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(
		"SELECT %s FROM contenuti_utente%s ORDER BY aggiornato_il DESC, id LIMIT $%d OFFSET $%d",
		colonne, dove, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("contenuti.Elenca: %w", err)
	}
	defer rows.Close()

	var out []contenuti.Contenuto
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("contenuti.Elenca scan: %w", err)
		}
		out = append(out, c)
	}
	return out, totale, rows.Err()
}
