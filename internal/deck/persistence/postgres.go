package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/lib/pq"
	"quintaedizione.api/internal/deck"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) deck.Repository {
	return &postgresRepository{db: db}
}

// SlotClasse legge ciò che la classe dà a quel livello dalla colonna
// classi_proprieta.incantesimi_di_classe (slot, trucchetti conosciuti).
func (r *postgresRepository) SlotClasse(ctx context.Context, idClasse string, livello int) (*deck.SlotClasse, error) {
	var nome string
	var progressione []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT c.nome, p.incantesimi_di_classe
		  FROM classi c
		  LEFT JOIN classi_proprieta p ON p.id_classe = c.id AND p.livello_classe = $2
		 WHERE c.id = $1`, idClasse, livello).Scan(&nome, &progressione)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("deck.SlotClasse: %w", err)
	}
	out := &deck.SlotClasse{Nome: nome}
	if len(progressione) == 0 {
		return out, nil
	}
	var dati struct {
		Slot []struct {
			Numero  int `json:"numero-slot"`
			Livello int `json:"livello-slot-incantesimo"`
		} `json:"slot-incantesimi"`
		Trucchetti int `json:"trucchetti-conosciuti"`
		// incantesimi concessi da un privilegio oltre il livello degli slot
		OltreSlot int `json:"livello-massimo-incantesimi"`
	}
	if err := json.Unmarshal(progressione, &dati); err != nil {
		return nil, fmt.Errorf("deck.SlotClasse %s livello %d: %w", idClasse, livello, err)
	}
	out.Trucchetti = dati.Trucchetti > 0
	for _, s := range dati.Slot {
		if s.Numero > 0 && s.Livello > out.LivelloMassimo {
			out.LivelloMassimo = s.Livello
		}
	}
	if dati.OltreSlot > out.LivelloMassimo {
		out.LivelloMassimo = dati.OltreSlot
	}
	return out, nil
}

func (r *postgresRepository) Sottoclasse(ctx context.Context, id string) (*deck.Sottoclasse, error) {
	var s deck.Sottoclasse
	err := r.db.QueryRowContext(ctx, `SELECT nome, id_classe FROM sottoclassi WHERE id = $1`, id).Scan(&s.Nome, &s.IDClasse)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("deck.Sottoclasse: %w", err)
	}
	return &s, nil
}

const colonneIncantesimo = `i.id, i.nome, i.livello, i.scuola_di_magia, i.concentrazione, i.rituale,
	COALESCE(i.doc_riferimento, ''),
	COALESCE((SELECT array_agg(ic.id_classe ORDER BY ic.id_classe) FROM incantesimi_classi ic WHERE ic.id_incantesimo = i.id), '{}')`

func (r *postgresRepository) incantesimi(ctx context.Context, dove string, args ...interface{}) ([]deck.IncantesimoCatalogo, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT "+colonneIncantesimo+" FROM incantesimi i WHERE "+dove+" ORDER BY i.livello, i.nome", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []deck.IncantesimoCatalogo
	for rows.Next() {
		var i deck.IncantesimoCatalogo
		if err := rows.Scan(&i.ID, &i.Nome, &i.Livello, &i.ScuolaDiMagia, &i.Concentrazione, &i.Rituale,
			&i.Documentazione, pq.Array(&i.Classi)); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func (r *postgresRepository) IncantesimiDiClassi(ctx context.Context, idClassi, documenti []string) ([]deck.IncantesimoCatalogo, error) {
	dove := `EXISTS (SELECT 1 FROM incantesimi_classi x WHERE x.id_incantesimo = i.id AND x.id_classe = ANY($1))`
	args := []interface{}{pq.Array(idClassi)}
	if len(documenti) > 0 {
		dove += ` AND i.doc_riferimento = ANY($2)`
		args = append(args, pq.Array(documenti))
	}
	out, err := r.incantesimi(ctx, dove, args...)
	if err != nil {
		return nil, fmt.Errorf("deck.IncantesimiDiClassi: %w", err)
	}
	return out, nil
}

func (r *postgresRepository) IncantesimiDiSottoclasse(ctx context.Context, idSottoclasse string, livelloClasse int) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT id_incantesimo FROM sottoclassi_incantesimi
		 WHERE id_sottoclasse = $1 AND livello <= $2 ORDER BY 1`, idSottoclasse, livelloClasse)
	if err != nil {
		return nil, fmt.Errorf("deck.IncantesimiDiSottoclasse: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("deck.IncantesimiDiSottoclasse: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (r *postgresRepository) IncantesimiPerID(ctx context.Context, ids []string) ([]deck.IncantesimoCatalogo, error) {
	out, err := r.incantesimi(ctx, `i.id = ANY($1)`, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("deck.IncantesimiPerID: %w", err)
	}
	return out, nil
}

func (r *postgresRepository) NomiClassi(ctx context.Context) (map[string]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, nome FROM classi`)
	if err != nil {
		return nil, fmt.Errorf("deck.NomiClassi: %w", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, nome string
		if err := rows.Scan(&id, &nome); err != nil {
			return nil, fmt.Errorf("deck.NomiClassi: %w", err)
		}
		out[id] = nome
	}
	return out, rows.Err()
}
