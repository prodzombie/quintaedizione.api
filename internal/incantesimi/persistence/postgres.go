package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/common/effetti"
	"quintaedizione.api/internal/incantesimi"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) incantesimi.Repository {
	return &postgresRepository{db: db}
}

// ---------------------------------------------------------------------------
// FindAll
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindAll(ctx context.Context, filtri incantesimi.FiltriIncantesimi) ([]incantesimi.Incantesimo, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if filtri.Nome != nil && *filtri.Nome != "" {
		conditions = append(conditions,
			fmt.Sprintf("LOWER(i.nome) LIKE LOWER($%d)", argIdx))
		args = append(args, "%"+*filtri.Nome+"%")
		argIdx++
	}

	if filtri.Livello != nil {
		conditions = append(conditions,
			fmt.Sprintf("i.livello = $%d", argIdx))
		args = append(args, *filtri.Livello)
		argIdx++
	}

	if filtri.ScuolaDiMagia != nil && *filtri.ScuolaDiMagia != "" {
		conditions = append(conditions,
			fmt.Sprintf("i.scuola_di_magia = $%d", argIdx))
		args = append(args, *filtri.ScuolaDiMagia)
		argIdx++
	}

	if filtri.TempoDiLancio != nil && *filtri.TempoDiLancio != "" {
		conditions = append(conditions,
			fmt.Sprintf("LOWER(i.tempo_di_lancio) LIKE LOWER($%d)", argIdx))
		args = append(args, "%"+*filtri.TempoDiLancio+"%")
		argIdx++
	}

	if filtri.Concentrazione != nil {
		conditions = append(conditions,
			fmt.Sprintf("i.concentrazione = $%d", argIdx))
		args = append(args, *filtri.Concentrazione)
		argIdx++
	}

	if filtri.Rituale != nil {
		conditions = append(conditions,
			fmt.Sprintf("i.rituale = $%d", argIdx))
		args = append(args, *filtri.Rituale)
		argIdx++
	}

	if filtri.Durata != nil && *filtri.Durata != "" {
		conditions = append(conditions,
			fmt.Sprintf("LOWER(i.durata) LIKE LOWER($%d)", argIdx))
		args = append(args, "%"+*filtri.Durata+"%")
		argIdx++
	}

	// Filtro per componenti (AND tra le componenti specificate)
	if len(filtri.Componenti) > 0 {
		for _, comp := range filtri.Componenti {
			conditions = append(conditions, fmt.Sprintf(
				"EXISTS (SELECT 1 FROM incantesimi_componenti ic WHERE ic.id_incantesimo = i.id AND ic.componente = $%d)",
				argIdx))
			args = append(args, comp)
			argIdx++
		}
	}

	// Filtro per classi: AND tra le classi specificate, oppure OR con
	// classi-modo=almeno-una (esito 92)
	if len(filtri.Classi) > 0 && filtri.ClassiAlmenoUna {
		segni := make([]string, len(filtri.Classi))
		for k, classe := range filtri.Classi {
			segni[k] = fmt.Sprintf("$%d", argIdx)
			args = append(args, classe)
			argIdx++
		}
		conditions = append(conditions, fmt.Sprintf(
			"EXISTS (SELECT 1 FROM incantesimi_classi icl WHERE icl.id_incantesimo = i.id AND icl.id_classe IN (%s))",
			strings.Join(segni, ", ")))
	} else if len(filtri.Classi) > 0 {
		for _, classe := range filtri.Classi {
			conditions = append(conditions, fmt.Sprintf(
				"EXISTS (SELECT 1 FROM incantesimi_classi icl WHERE icl.id_incantesimo = i.id AND icl.id_classe = $%d)",
				argIdx))
			args = append(args, classe)
			argIdx++
		}
	}

	if len(filtri.DocumentazioneRiferimento) > 0 {
		placeholders := []string{}
		for _, doc := range filtri.DocumentazioneRiferimento {
			placeholders = append(placeholders, fmt.Sprintf("$%d", argIdx))
			args = append(args, doc)
			argIdx++
		}
		conditions = append(conditions,
			fmt.Sprintf("i.doc_riferimento IN (%s)",
				strings.Join(placeholders, ",")))
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	order := "i.livello ASC, i.nome ASC"
	if filtri.Sort != nil && *filtri.Sort == "desc" {
		order = "i.livello DESC, i.nome DESC"
	}

	// Count totale
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM incantesimi i %s`, where)
	var totale int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("FindAll count: %w", err)
	}

	// Query principale
	query := fmt.Sprintf(`
		SELECT
			i.id,
			i.nome,
			i.tipo_elemento,
			i.livello,
			i.scuola_di_magia,
			i.tempo_di_lancio,
			i.bersaglio,
			i.tipo_area,
			i.concentrazione,
			i.sempre_preparato,
			i.rituale,
			i.durata,
			i.descrizione,
			i.componenti_materiali,
			i.doc_riferimento,
			i.gittata_tipo,
			i.gittata_distanza,
			i.gittata_min,
			i.gittata_max,
			i.gittata_unita,
			i.area_valore,
			i.area_unita,
			i.effetto_incantesimo,
			i.effetti_avanzati,
			i.durata_dettaglio,
			i.sintesi,
			i.tabella
		FROM incantesimi i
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

	var lista []incantesimi.Incantesimo
	for rows.Next() {
		inc, err := r.scanIncantesimo(rows)
		if err != nil {
			return nil, 0, err
		}

		if err := r.loadRelazioni(ctx, inc); err != nil {
			return nil, 0, err
		}

		lista = append(lista, *inc)
	}

	return lista, totale, nil
}

// ---------------------------------------------------------------------------
// FindByID
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindByID(ctx context.Context, id string) (*incantesimi.Incantesimo, error) {
	query := `
		SELECT
			i.id,
			i.nome,
			i.tipo_elemento,
			i.livello,
			i.scuola_di_magia,
			i.tempo_di_lancio,
			i.bersaglio,
			i.tipo_area,
			i.concentrazione,
			i.sempre_preparato,
			i.rituale,
			i.durata,
			i.descrizione,
			i.componenti_materiali,
			i.doc_riferimento,
			i.gittata_tipo,
			i.gittata_distanza,
			i.gittata_min,
			i.gittata_max,
			i.gittata_unita,
			i.area_valore,
			i.area_unita,
			i.effetto_incantesimo,
			i.effetti_avanzati,
			i.durata_dettaglio,
			i.sintesi,
			i.tabella
		FROM incantesimi i
		WHERE i.id = $1
	`

	row := r.db.QueryRowContext(ctx, query, id)
	inc, err := r.scanIncantesimo(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindByID: %w", err)
	}

	if err := r.loadRelazioni(ctx, inc); err != nil {
		return nil, err
	}

	return inc, nil
}

// ---------------------------------------------------------------------------
// Helper: scan
// ---------------------------------------------------------------------------

type scanner interface {
	Scan(dest ...interface{}) error
}

func (r *postgresRepository) scanIncantesimo(s scanner) (*incantesimi.Incantesimo, error) {
	var inc incantesimi.Incantesimo
	var bersaglio, tipoArea, compMateriali sql.NullString
	var gittataDistanza, gittataUnita, gittataTipo, areaUnita sql.NullString
	var gittataMin, gittataMax, areaValore sql.NullFloat64
	var effettoJSON effetti.EffettoIncantesimoJSONB
	var durataDettaglioJSON, tabellaJSON []byte
	var effettiAvanzati, sintesi sql.NullString

	err := s.Scan(
		&inc.ID,
		&inc.Nome,
		&inc.TipoElemento,
		&inc.Livello,
		&inc.ScuolaDiMagia,
		&inc.TempoDiLancio,
		&bersaglio,
		&tipoArea,
		&inc.Concentrazione,
		&inc.SemprePrepara,
		&inc.Rituale,
		&inc.Durata,
		&inc.Descrizione,
		&compMateriali,
		&inc.DocumentazioneRiferimento,
		&gittataTipo, // gittata_tipo (scartato, usato solo per ricostruire)
		&gittataDistanza,
		&gittataMin,
		&gittataMax,
		&gittataUnita,
		&areaValore,
		&areaUnita,
		&effettoJSON,
		&effettiAvanzati,
		&durataDettaglioJSON,
		&sintesi,
		&tabellaJSON,
	)
	if err != nil {
		return nil, err
	}
	if durataDettaglioJSON != nil {
		if err := json.Unmarshal(durataDettaglioJSON, &inc.DurataDettaglio); err != nil {
			return nil, fmt.Errorf("scanIncantesimo durata_dettaglio: %w", err)
		}
	}
	if effettiAvanzati.Valid && effettiAvanzati.String != "" {
		inc.EffettiAvanzati = &effettiAvanzati.String
	}
	if sintesi.Valid && sintesi.String != "" {
		inc.Sintesi = &sintesi.String
	}
	if len(tabellaJSON) > 0 && string(tabellaJSON) != "null" {
		inc.Tabella = json.RawMessage(tabellaJSON)
	}

	// Campi nullable
	if bersaglio.Valid {
		inc.Bersaglio = &bersaglio.String
	}
	if tipoArea.Valid {
		inc.TipoArea = &tipoArea.String
	}
	if compMateriali.Valid {
		inc.ComponentiMateriali = &compMateriali.String
	}

	// Ricostruisci Gittata (oneOf a tre rami, distinti da gittata_tipo)
	if gittataDistanza.Valid && gittataTipo.String == "descrittiva" {
		// Gittata descrittiva (testo libero, es. "Illimitata")
		inc.Gittata = incantesimi.GittataIncantesimo{
			Descrizione: &gittataDistanza.String,
		}
	} else if gittataDistanza.Valid {
		// Gittata ravvicinata (Tocco / Sé Stessi)
		inc.Gittata = incantesimi.GittataIncantesimo{
			Distanza: &gittataDistanza.String,
		}
	} else if gittataMax.Valid {
		// Gittata normale
		min := float64(gittataMin.Float64)
		max := float64(gittataMax.Float64)
		unita := gittataUnita.String
		inc.Gittata = incantesimi.GittataIncantesimo{
			DistanzaMinima:  &min,
			DistanzaMassima: &max,
			UnitaDiMisura:   &unita,
		}
	}

	// Area
	if areaValore.Valid {
		inc.Area = &common.Misura{
			Valore:        float64(areaValore.Float64),
			UnitaDiMisura: areaUnita.String,
		}
	}

	// Effetto incantesimo JSONB
	inc.EffettoIncantesimo = []effetti.EffettoIncantesimo(effettoJSON)

	return &inc, nil
}

// ---------------------------------------------------------------------------
// Helper: carica relazioni
// ---------------------------------------------------------------------------

func (r *postgresRepository) loadRelazioni(ctx context.Context, inc *incantesimi.Incantesimo) error {
	var err error

	if inc.Componenti, err = r.loadComponenti(ctx, inc.ID); err != nil {
		return err
	}

	if inc.Classi, err = r.loadClassi(ctx, inc.ID); err != nil {
		return err
	}

	return nil
}

// loadComponenti restituisce le componenti nell'ordine del gioco (V, S, M),
// non in quello alfabetico degli id.
func (r *postgresRepository) loadComponenti(ctx context.Context, id string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT componente FROM incantesimi_componenti
		 WHERE id_incantesimo = $1
		 ORDER BY CASE componente WHEN 'V' THEN 1 WHEN 'S' THEN 2 WHEN 'M' THEN 3 ELSE 4 END, id`, id)
	if err != nil {
		return nil, fmt.Errorf("loadComponenti: %w", err)
	}
	defer rows.Close()

	var result []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		result = append(result, c)
	}

	if result == nil {
		result = []string{}
	}
	return result, nil
}

func (r *postgresRepository) loadClassi(ctx context.Context, id string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id_classe FROM incantesimi_classi
		 WHERE id_incantesimo = $1 ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("loadClassi: %w", err)
	}
	defer rows.Close()

	var result []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		result = append(result, c)
	}

	if result == nil {
		result = []string{}
	}
	return result, nil
}
