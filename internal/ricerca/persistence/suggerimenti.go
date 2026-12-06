package persistence

import (
	"context"
	"fmt"
	"strings"

	"quintaedizione.api/internal/ricerca"
)

// accenti → lettera base, applicato sia ai nomi (in SQL, con translate) sia
// al testo cercato (in Go): "oscurita" trova "Oscurità"
const (
	accentati = "àáâèéêìíîòóôùúû"
	base      = "aaaeeeiiiooouuu"
)

var normalizzaAccenti = strings.NewReplacer(
	"à", "a", "á", "a", "â", "a", "è", "e", "é", "e", "ê", "e",
	"ì", "i", "í", "i", "î", "i", "ò", "o", "ó", "o", "ô", "o",
	"ù", "u", "ú", "u", "û", "u",
)

// escapeLike neutralizza i caratteri speciali di LIKE nel testo cercato.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// Suggerisci esegue un'unica query UNION ALL sulle tabelle dei tipi
// richiesti. Rango: 0 = il nome inizia con q, 1 = una parola del nome inizia
// con q, 2 = il nome contiene q; a parità di rango, nomi più corti prima.
func (r *postgresRepository) Suggerisci(ctx context.Context, q string, tipi []ricerca.TipoRicerca, limit int) ([]ricerca.Suggerimento, error) {
	testo := escapeLike(normalizzaAccenti.Replace(strings.ToLower(q)))
	parti := make([]string, 0, len(tipi))
	for _, t := range tipi {
		tn, ok := ricerca.TabelleNome[t]
		if !ok {
			continue
		}
		col := fmt.Sprintf("translate(lower(%s), '%s', '%s')", tn.Colonna, accentati, base)
		idClasse := "NULL::text"
		if t == ricerca.TipoSottoclassi {
			idClasse = "id_classe::text"
		}
		parti = append(parti, fmt.Sprintf(`
			SELECT '%s' AS tipo, id, %s AS nome, %s AS id_classe,
				CASE WHEN %s LIKE $1 ESCAPE '\' THEN 0
				     WHEN %s LIKE $2 ESCAPE '\' THEN 1
				     ELSE 2 END AS rango
			FROM %s
			WHERE %s LIKE $3 ESCAPE '\'`,
			t, tn.Colonna, idClasse, col, col, tn.Tabella, col))
	}
	if len(parti) == 0 {
		return []ricerca.Suggerimento{}, nil
	}
	// subquery: l'ORDER BY di una UNION accetta solo nomi di colonna, non
	// espressioni come length(nome)
	query := "SELECT tipo, id, nome, id_classe, rango FROM (" +
		strings.Join(parti, "\nUNION ALL") +
		"\n) s\nORDER BY rango, length(nome), nome\nLIMIT $4"

	rows, err := r.db.QueryContext(ctx, query,
		testo+"%", "% "+testo+"%", "%"+testo+"%", limit)
	if err != nil {
		return nil, fmt.Errorf("Suggerisci: %w", err)
	}
	defer rows.Close()

	var out []ricerca.Suggerimento
	for rows.Next() {
		var s ricerca.Suggerimento
		var tipo string
		var idClasse *string
		var rango int
		if err := rows.Scan(&tipo, &s.ID, &s.Nome, &idClasse, &rango); err != nil {
			return nil, fmt.Errorf("Suggerisci scan: %w", err)
		}
		s.Tipo = ricerca.TipoRicerca(tipo)
		s.IDClasseAssociata = idClasse
		out = append(out, s)
	}
	return out, rows.Err()
}
