package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/lib/pq"
	"quintaedizione.api/internal/incontri"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) incontri.Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) BudgetPE(ctx context.Context) ([]incontri.BudgetLivello, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT livello, facile, media, difficile FROM incontri_budget_pe ORDER BY livello`)
	if err != nil {
		return nil, fmt.Errorf("BudgetPE: %w", err)
	}
	defer rows.Close()

	var out []incontri.BudgetLivello
	for rows.Next() {
		var b incontri.BudgetLivello
		if err := rows.Scan(&b.Livello, &b.Facile, &b.Media, &b.Difficile); err != nil {
			return nil, fmt.Errorf("BudgetPE scan: %w", err)
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// PEMostri legge nome, grado sfida e punti esperienza dei mostri indicati: i
// PE base (situazione assente) e quelli "nella tana", se presenti.
func (r *postgresRepository) PEMostri(ctx context.Context, ids []string) (map[string]incontri.MostroPE, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT m.id, m.nome, m.grado_sfida,
		       (SELECT p.valore FROM mostri_punti_esperienza p
		         WHERE p.id_mostro = m.id AND p.situazione IS NULL
		         ORDER BY p.id LIMIT 1),
		       (SELECT p.valore FROM mostri_punti_esperienza p
		         WHERE p.id_mostro = m.id AND p.situazione = 'nella tana'
		         ORDER BY p.id LIMIT 1)
		FROM mostri m
		WHERE m.id = ANY($1)`, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("PEMostri: %w", err)
	}
	defer rows.Close()

	out := make(map[string]incontri.MostroPE, len(ids))
	for rows.Next() {
		var m incontri.MostroPE
		var pe, peTana sql.NullInt64
		var gs sql.NullFloat64
		if err := rows.Scan(&m.ID, &m.Nome, &gs, &pe, &peTana); err != nil {
			return nil, fmt.Errorf("PEMostri scan: %w", err)
		}
		m.GradoSfida = gs.Float64
		if pe.Valid {
			v := int(pe.Int64)
			m.PE = &v
		}
		if peTana.Valid {
			v := int(peTana.Int64)
			m.PETana = &v
		}
		out[m.ID] = m
	}
	return out, rows.Err()
}

// elencoMostriBase: un mostro per riga con i PE base e quelli nella tana.
const elencoMostriBase = `
	SELECT m.id, m.nome, m.taglia, m.tipo_creatura, m.grado_sfida,
	       (SELECT p.valore FROM mostri_punti_esperienza p
	         WHERE p.id_mostro = m.id AND p.situazione IS NULL
	         ORDER BY p.id LIMIT 1) AS pe,
	       (SELECT p.valore FROM mostri_punti_esperienza p
	         WHERE p.id_mostro = m.id AND p.situazione = 'nella tana'
	         ORDER BY p.id LIMIT 1) AS pe_tana
	FROM mostri m`

// ElencoMostri applica i filtri all'elenco leggero. Ordine: PE decrescenti
// (i mostri più impegnativi che rientrano nel budget per primi), poi nome; i
// mostri senza PE in fondo.
func (r *postgresRepository) ElencoMostri(ctx context.Context, f incontri.FiltriMostri) ([]incontri.MostroElenco, int, error) {
	var condizioni []string
	var args []interface{}
	aggiungi := func(condizione string, valore interface{}) {
		args = append(args, valore)
		condizioni = append(condizioni, fmt.Sprintf(condizione, len(args)))
	}
	if f.Nome != "" {
		// i caratteri jolly di LIKE nel testo cercato valgono come testo
		testo := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Nome)
		aggiungi(`b.nome ILIKE $%d ESCAPE '\'`, "%"+testo+"%")
	}
	if f.TipoCreatura != "" {
		aggiungi("b.tipo_creatura = $%d", f.TipoCreatura)
	}
	if f.Habitat != "" {
		aggiungi("EXISTS (SELECT 1 FROM mostri_habitat mh WHERE mh.id_mostro = b.id AND mh.id_habitat = $%d)", f.Habitat)
	}
	if f.Taglia != "" {
		aggiungi("b.taglia = $%d", f.Taglia)
	}
	if f.GradoSfida != nil {
		aggiungi("b.grado_sfida = $%d", *f.GradoSfida)
	}
	if f.PEMassimo != nil {
		aggiungi("b.pe <= $%d", *f.PEMassimo)
	}
	dove := ""
	if len(condizioni) > 0 {
		dove = " WHERE " + strings.Join(condizioni, " AND ")
	}
	base := "FROM (" + elencoMostriBase + ") b" + dove

	var totale int
	if err := r.db.QueryRowContext(ctx, "SELECT count(*) "+base, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("ElencoMostri conteggio: %w", err)
	}
	args = append(args, f.Limit, f.Offset)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(
		"SELECT b.id, b.nome, b.taglia, b.tipo_creatura, b.grado_sfida, b.pe, b.pe_tana %s ORDER BY b.pe DESC NULLS LAST, b.nome LIMIT $%d OFFSET $%d",
		base, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("ElencoMostri: %w", err)
	}
	defer rows.Close()

	var out []incontri.MostroElenco
	for rows.Next() {
		var m incontri.MostroElenco
		var taglia, tipo sql.NullString
		var gs sql.NullFloat64
		var pe, peTana sql.NullInt64
		if err := rows.Scan(&m.ID, &m.Nome, &taglia, &tipo, &gs, &pe, &peTana); err != nil {
			return nil, 0, fmt.Errorf("ElencoMostri scan: %w", err)
		}
		m.Taglia, m.TipoCreatura = taglia.String, tipo.String
		if gs.Valid {
			m.GradoSfida = &gs.Float64
		}
		if pe.Valid {
			v := int(pe.Int64)
			m.PE = &v
		}
		if peTana.Valid {
			v := int(peTana.Int64)
			m.PENellaTana = &v
		}
		out = append(out, m)
	}
	return out, totale, rows.Err()
}
