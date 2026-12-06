package persistence

import (
	"context"
	"database/sql"
	"fmt"

	"quintaedizione.api/internal/archivio"
)

type postgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository: l'archivio sulle tabelle archivio_documenti e
// archivio_immagini.
func NewPostgresRepository(db *sql.DB) archivio.Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) Elenca(ctx context.Context, p archivio.Proprietario, strumento string) ([]archivio.Riassunto, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, nome, livello, aggiornato_il FROM archivio_documenti
		 WHERE owner_type = $1 AND owner_id = $2 AND strumento = $3
		 ORDER BY aggiornato_il DESC, id`, p.OwnerType, p.OwnerID, strumento)
	if err != nil {
		return nil, fmt.Errorf("archivio.Elenca: %w", err)
	}
	defer rows.Close()
	var out []archivio.Riassunto
	for rows.Next() {
		var v archivio.Riassunto
		if err := rows.Scan(&v.ID, &v.Nome, &v.Livello, &v.Aggiornata); err != nil {
			return nil, fmt.Errorf("archivio.Elenca: %w", err)
		}
		v.Aggiornata = v.Aggiornata.UTC()
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("archivio.Elenca: %w", err)
	}
	return out, nil
}

func (r *postgresRepository) Leggi(ctx context.Context, p archivio.Proprietario, strumento, id string) (*archivio.Documento, error) {
	d := archivio.Documento{Strumento: strumento, ID: id}
	var dati []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT nome, livello, dati, aggiornato_il FROM archivio_documenti
		 WHERE owner_type = $1 AND owner_id = $2 AND strumento = $3 AND id = $4`,
		p.OwnerType, p.OwnerID, strumento, id).Scan(&d.Nome, &d.Livello, &dati, &d.Aggiornato)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("archivio.Leggi: %w", err)
	}
	d.Dati = dati
	return &d, nil
}

func (r *postgresRepository) Salva(ctx context.Context, p archivio.Proprietario, d archivio.Documento) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO archivio_documenti (owner_type, owner_id, strumento, id, nome, livello, dati, creato_il, aggiornato_il)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8, $8)
		ON CONFLICT (owner_type, owner_id, strumento, id)
		DO UPDATE SET nome = EXCLUDED.nome, livello = EXCLUDED.livello, dati = EXCLUDED.dati, aggiornato_il = EXCLUDED.aggiornato_il`,
		p.OwnerType, p.OwnerID, d.Strumento, d.ID, d.Nome, d.Livello, string(d.Dati), d.Aggiornato)
	if err != nil {
		return fmt.Errorf("archivio.Salva: %w", err)
	}
	return nil
}

func (r *postgresRepository) Elimina(ctx context.Context, p archivio.Proprietario, strumento, id string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		DELETE FROM archivio_documenti WHERE owner_type = $1 AND owner_id = $2 AND strumento = $3 AND id = $4`,
		p.OwnerType, p.OwnerID, strumento, id)
	if err != nil {
		return false, fmt.Errorf("archivio.Elimina: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *postgresRepository) ContaDocumenti(ctx context.Context, p archivio.Proprietario) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM archivio_documenti WHERE owner_type = $1 AND owner_id = $2`,
		p.OwnerType, p.OwnerID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("archivio.ContaDocumenti: %w", err)
	}
	return n, nil
}

func (r *postgresRepository) EsisteDocumento(ctx context.Context, p archivio.Proprietario, strumento, id string) (bool, error) {
	var esiste bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM archivio_documenti WHERE owner_type = $1 AND owner_id = $2 AND strumento = $3 AND id = $4)`,
		p.OwnerType, p.OwnerID, strumento, id).Scan(&esiste)
	if err != nil {
		return false, fmt.Errorf("archivio.EsisteDocumento: %w", err)
	}
	return esiste, nil
}

func (r *postgresRepository) SalvaImmagine(ctx context.Context, p archivio.Proprietario, i archivio.Immagine) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO archivio_immagini (owner_type, owner_id, nome, tipo, dimensione, contenuto)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (owner_type, owner_id, nome) DO NOTHING`,
		p.OwnerType, p.OwnerID, i.Nome, i.Tipo, len(i.Contenuto), i.Contenuto)
	if err != nil {
		return fmt.Errorf("archivio.SalvaImmagine: %w", err)
	}
	return nil
}

func (r *postgresRepository) LeggiImmagine(ctx context.Context, p archivio.Proprietario, nome string) (*archivio.Immagine, error) {
	i := archivio.Immagine{Nome: nome}
	err := r.db.QueryRowContext(ctx, `
		SELECT tipo, contenuto FROM archivio_immagini WHERE owner_type = $1 AND owner_id = $2 AND nome = $3`,
		p.OwnerType, p.OwnerID, nome).Scan(&i.Tipo, &i.Contenuto)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("archivio.LeggiImmagine: %w", err)
	}
	return &i, nil
}

func (r *postgresRepository) ContaImmagini(ctx context.Context, p archivio.Proprietario) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM archivio_immagini WHERE owner_type = $1 AND owner_id = $2`,
		p.OwnerType, p.OwnerID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("archivio.ContaImmagini: %w", err)
	}
	return n, nil
}
