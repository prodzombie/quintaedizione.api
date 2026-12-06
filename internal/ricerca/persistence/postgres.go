package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	
	"encoding/json"
	
	"quintaedizione.api/internal/oggetti"
	oggettipersistence     "quintaedizione.api/internal/oggetti/persistence"
	"quintaedizione.api/internal/incantesimi"
	incantesimipersistence "quintaedizione.api/internal/incantesimi/persistence"
	"quintaedizione.api/internal/mostri"
	mostripersistence      "quintaedizione.api/internal/mostri/persistence"
	"quintaedizione.api/internal/specie"
	speciepersistence      "quintaedizione.api/internal/specie/persistence"
	"quintaedizione.api/internal/classi"
	classipersistence      "quintaedizione.api/internal/classi/persistence"
	"quintaedizione.api/internal/background"
	backgroundpersistence  "quintaedizione.api/internal/background/persistence"
	"quintaedizione.api/internal/talenti"
	talentipersistence     "quintaedizione.api/internal/talenti/persistence"
	"quintaedizione.api/internal/maestrie"
	maestriepersistence    "quintaedizione.api/internal/maestrie/persistence"
	"quintaedizione.api/internal/condizioni"
	condizionipersistence  "quintaedizione.api/internal/condizioni/persistence"
	"quintaedizione.api/internal/regole"
	regolepersistence      "quintaedizione.api/internal/regole/persistence"
	"quintaedizione.api/internal/linguaggi"
	linguaggipersistence   "quintaedizione.api/internal/linguaggi/persistence"

	"quintaedizione.api/internal/ricerca"
)

type postgresRepository struct {
	db *sql.DB
	
	// Repository specifici per il caricamento completo
    oggettiRepo    oggetti.Repository
	incantesimiRepo incantesimi.Repository
	mostriRepo     mostri.Repository
	specieRepo     specie.Repository
	classiRepo     classi.Repository
	bgRepo         background.Repository
	talentiRepo    talenti.Repository
	maestrieRepo   maestrie.Repository
	condizioniRepo condizioni.Repository
	regoleRepo     regole.Repository
	linguaggiRepo  linguaggi.Repository
}

func NewPostgresRepository(db *sql.DB) ricerca.Repository {
	return &postgresRepository{db: db,
        oggettiRepo:     oggettipersistence.NewPostgresRepository(db),
        incantesimiRepo: incantesimipersistence.NewPostgresRepository(db),
        mostriRepo:      mostripersistence.NewPostgresRepository(db),
        specieRepo:      speciepersistence.NewPostgresRepository(db),
        classiRepo:      classipersistence.NewPostgresRepository(db),
        bgRepo:          backgroundpersistence.NewPostgresRepository(db),
        talentiRepo:     talentipersistence.NewPostgresRepository(db),
        maestrieRepo:    maestriepersistence.NewPostgresRepository(db),
        condizioniRepo:  condizionipersistence.NewPostgresRepository(db),
        regoleRepo:      regolepersistence.NewPostgresRepository(db),
        linguaggiRepo:   linguaggipersistence.NewPostgresRepository(db),
	}
}

// ---------------------------------------------------------------------------
// Cerca — dispatcher per tipo
// ---------------------------------------------------------------------------

func (r *postgresRepository) Cerca(ctx context.Context, tipo ricerca.TipoRicerca, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	switch tipo {
	case ricerca.TipoClassi:
		return r.cercaClassi(ctx, req)
	case ricerca.TipoSottoclassi:
		return r.cercaSottoclassi(ctx, req)
	case ricerca.TipoMostri:
		return r.cercaMostri(ctx, req)
	case ricerca.TipoIncantesimi:
		return r.cercaIncantesimi(ctx, req)
	case ricerca.TipoSpecie:
		return r.cercaSpecie(ctx, req)
	case ricerca.TipoBackground:
		return r.cercaBackground(ctx, req)
	case ricerca.TipoOggetti:
		return r.cercaOggetti(ctx, req)
	case ricerca.TipoTalenti:
		return r.cercaTalenti(ctx, req)
	case ricerca.TipoMaestrie:
		return r.cercaMaestrie(ctx, req)
	case ricerca.TipoRegole:
		return r.cercaRegole(ctx, req)
	case ricerca.TipoCondizioni:
		return r.cercaCondizioni(ctx, req)
	case ricerca.TipoLinguaggi:
		return r.cercaLinguaggi(ctx, req)
	default:
		return nil, 0, fmt.Errorf("tipo non gestito: %s", tipo)
	}
}

// scanRows converte sql.Rows in []map[string]interface{}
func scanRows(rows *sql.Rows) ([]map[string]interface{}, int, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil,0, err
	}

	var results []map[string]interface{}

	for rows.Next() {
		// Crea slice di interface{} per scan
		values := make([]interface{}, len(cols))
		valuePtrs := make([]interface{}, len(cols))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil,0, err
		}

		record := make(map[string]interface{})
		for i, col := range cols {
			val := values[i]
			// Converti []byte → string per leggibilità
			if b, ok := val.([]byte); ok {
				val = string(b)
			}
			record[col] = val
		}

		results = append(results, record)
	}

	return results, len(results), nil
}

// ---------------------------------------------------------------------------
// Implementazioni per tipo
// ---------------------------------------------------------------------------

func (r *postgresRepository) cercaClassi(ctx context.Context, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	limit, offset := getLimitOffset(req)
	condizione := getCondizione(req)

	ids, totale, err := r.findIDs(
		ctx,
		"classi", "cl",
		req.PerimetroRicerca, condizione,
		ricerca.ColonneTipo[ricerca.TipoClassi],
		req.OrdinaPerCampo, req.Sort,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	results := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		entity, err := r.classiRepo.FindByID(ctx, id)
		if err != nil || entity == nil {
			continue
		}
		m, err := toMap(entity)
		if err != nil {
			continue
		}
		results = append(results, m)
	}

	return results, totale, nil
}

func (r *postgresRepository) cercaSottoclassi(ctx context.Context, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	limit, offset := getLimitOffset(req)
	condizione := getCondizione(req)

	ids, totale, err := r.findIDs(
		ctx,
		"sottoclassi", "sc",
		req.PerimetroRicerca, condizione,
		ricerca.ColonneTipo[ricerca.TipoSottoclassi],
		req.OrdinaPerCampo, req.Sort,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	results := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		entity, err := r.classiRepo.FindSottoclassiByID(ctx, id)
		if err != nil || entity == nil {
			continue
		}
		m, err := toMap(entity)
		if err != nil {
			continue
		}
		results = append(results, m)
	}

	return results, totale, nil
}

func (r *postgresRepository) cercaMostri(ctx context.Context, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	limit, offset := getLimitOffset(req)
	condizione := getCondizione(req)

	ids, totale, err := r.findIDs(
		ctx,
		"mostri", "m",
		req.PerimetroRicerca, condizione,
		ricerca.ColonneTipo[ricerca.TipoMostri],
		req.OrdinaPerCampo, req.Sort,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	results := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		entity, err := r.mostriRepo.FindByID(ctx, id)
		if err != nil || entity == nil {
			continue
		}
		m, err := toMap(entity)
		if err != nil {
			continue
		}
		results = append(results, m)
	}

	return results, totale, nil
}

func (r *postgresRepository) cercaIncantesimi(ctx context.Context, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	limit, offset := getLimitOffset(req)
	condizione := getCondizione(req)

	ids, totale, err := r.findIDs(
		ctx,
		"incantesimi", "i",
		req.PerimetroRicerca, condizione,
		ricerca.ColonneTipo[ricerca.TipoIncantesimi],
		req.OrdinaPerCampo, req.Sort,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	results := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		entity, err := r.incantesimiRepo.FindByID(ctx, id)
		if err != nil || entity == nil {
			continue
		}
		m, err := toMap(entity)
		if err != nil {
			continue
		}
		results = append(results, m)
	}

	return results, totale, nil
}

func (r *postgresRepository) cercaSpecie(ctx context.Context, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	limit, offset := getLimitOffset(req)
	condizione := getCondizione(req)

	ids, totale, err := r.findIDs(
		ctx,
		"specie", "s",
		req.PerimetroRicerca, condizione,
		ricerca.ColonneTipo[ricerca.TipoSpecie],
		req.OrdinaPerCampo, req.Sort,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	results := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		entity, err := r.specieRepo.FindByID(ctx, id)

		if err != nil || entity == nil {
			continue
		}
		
		m, err := toMap(entity)
		if err != nil {
			continue
		}
		results = append(results, m)
	}

	return results, totale, nil
}

func (r *postgresRepository) cercaBackground(ctx context.Context, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	limit, offset := getLimitOffset(req)
	condizione := getCondizione(req)

	ids, totale, err := r.findIDs(
		ctx,
		"background", "b",
		req.PerimetroRicerca, condizione,
		ricerca.ColonneTipo[ricerca.TipoBackground],
		req.OrdinaPerCampo, req.Sort,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	results := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		entity, err := r.bgRepo.FindByID(ctx, id)
		if err != nil || entity == nil {
			continue
		}
		m, err := toMap(entity)
		if err != nil {
			continue
		}
		results = append(results, m)
	}

	return results, totale, nil
}

func (r *postgresRepository) cercaOggetti(ctx context.Context, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	limit, offset := getLimitOffset(req)
	condizione := getCondizione(req)

	ids, totale, err := r.findIDs(
		ctx,
		"oggetti", "o",
		req.PerimetroRicerca, condizione,
		ricerca.ColonneTipo[ricerca.TipoOggetti],
		req.OrdinaPerCampo, req.Sort,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	results := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		entity, err := r.oggettiRepo.GetOggettoByID(ctx, id)
		if err != nil || entity == nil {
			continue
		}
		m, err := toMap(entity)
		if err != nil {
			continue
		}
		results = append(results, m)
	}

	return results, totale, nil
}

func (r *postgresRepository) cercaTalenti(ctx context.Context, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	limit, offset := getLimitOffset(req)
	condizione := getCondizione(req)

	ids, totale, err := r.findIDs(
		ctx,
		"talenti", "t",
		req.PerimetroRicerca, condizione,
		ricerca.ColonneTipo[ricerca.TipoTalenti],
		req.OrdinaPerCampo, req.Sort,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	results := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		entity, err := r.talentiRepo.FindByID(ctx, id)
		if err != nil || entity == nil {
			continue
		}
		m, err := toMap(entity)
		if err != nil {
			continue
		}
		results = append(results, m)
	}

	return results, totale, nil
}

func (r *postgresRepository) cercaMaestrie(ctx context.Context, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	limit, offset := getLimitOffset(req)
	condizione := getCondizione(req)

	ids, totale, err := r.findIDs(
		ctx,
		"maestrie", "ma",
		req.PerimetroRicerca, condizione,
		ricerca.ColonneTipo[ricerca.TipoMaestrie],
		req.OrdinaPerCampo, req.Sort,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	results := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		entity, err := r.maestrieRepo.FindByID(ctx, id)
		if err != nil || entity == nil {
			continue
		}
		m, err := toMap(entity)
		if err != nil {
			continue
		}
		results = append(results, m)
	}

	return results, totale, nil
}

func (r *postgresRepository) cercaRegole(ctx context.Context, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	limit, offset := getLimitOffset(req)
	condizione := getCondizione(req)

	ids, totale, err := r.findIDs(
		ctx,
		"regole", "r",
		req.PerimetroRicerca, condizione,
		ricerca.ColonneTipo[ricerca.TipoRegole],
		req.OrdinaPerCampo, req.Sort,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	results := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		entity, err := r.regoleRepo.FindByID(ctx, id)
		if err != nil || entity == nil {
			continue
		}
		m, err := toMap(entity)
		if err != nil {
			continue
		}
		results = append(results, m)
	}

	return results, totale, nil
}

func (r *postgresRepository) cercaCondizioni(ctx context.Context, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	limit, offset := getLimitOffset(req)
	condizione := getCondizione(req)

	// Condizioni usa tipo_di_condizione come campo "nome"
	ids, totale, err := r.findIDsCustomOrder(
		ctx,
		"condizioni", "c",
		req.PerimetroRicerca, condizione,
		ricerca.ColonneTipo[ricerca.TipoCondizioni],
		req.OrdinaPerCampo, req.Sort,
		"c.tipo_di_condizione",
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	results := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		entity, err := r.condizioniRepo.FindByID(ctx, id)
		if err != nil || entity == nil {
			continue
		}
		m, err := toMap(entity)
		if err != nil {
			continue
		}
		results = append(results, m)
	}

	return results, totale, nil
}

func (r *postgresRepository) cercaLinguaggi(ctx context.Context, req ricerca.ContestoRicerca) ([]map[string]interface{}, int, error) {
	limit, offset := getLimitOffset(req)
	condizione := getCondizione(req)

	ids, totale, err := r.findIDs(
		ctx,
		"linguaggi", "l",
		req.PerimetroRicerca, condizione,
		ricerca.ColonneTipo[ricerca.TipoLinguaggi],
		req.OrdinaPerCampo, req.Sort,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}

	results := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		entity, err := r.linguaggiRepo.FindByID(ctx, id)
		if err != nil || entity == nil {
			continue
		}
		m, err := toMap(entity)
		if err != nil {
			continue
		}
		results = append(results, m)
	}

	return results, totale, nil
}

// toMap converte qualsiasi struct in map[string]interface{}
// tramite JSON round-trip — garantisce i tag JSON (kebab-case)
func toMap(v interface{}) (map[string]interface{}, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func (r *postgresRepository) findIDs(
	ctx context.Context,
	table, alias string,
	perimetro []ricerca.CampoRicerca,
	condizione string,
	colonneValide map[string]string,
	ordinaPerCampo *string,
	sort *string,
	limit, offset int,
) ([]string, int, error) {
	where, args, argIdx := buildWhere(perimetro, condizione, colonneValide)
	order := buildOrder(alias+".nome", ordinaPerCampo, sort, colonneValide)

	// Count
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s %s %s`, table, alias, where)
	var totale int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("findIDs count [%s]: %w", table, err)
	}

	// IDs
	limitClause, limitArgs := buildLimitOffset(limit, offset, argIdx)
	allArgs := append(args, limitArgs...)

	query := fmt.Sprintf(
		`SELECT %s.id FROM %s %s %s %s %s`,
		alias, table, alias, where, order, limitClause,
	)

	rows, err := r.db.QueryContext(ctx, query, allArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("findIDs query [%s]: %w", table, err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, 0, err
		}
		ids = append(ids, id)
	}

	return ids, totale, nil
}

// ---------------------------------------------------------------------------
// findIDsCustomOrder — per tabelle con campo ordinamento diverso da "nome"
// ---------------------------------------------------------------------------

func (r *postgresRepository) findIDsCustomOrder(
	ctx context.Context,
	table, alias string,
	perimetro []ricerca.CampoRicerca,
	condizione string,
	colonneValide map[string]string,
	ordinaPerCampo *string,
	sort *string,
	defaultOrderCol string,
	limit, offset int,
) ([]string, int, error) {
	where, args, argIdx := buildWhere(perimetro, condizione, colonneValide)
	order := buildOrder(defaultOrderCol, ordinaPerCampo, sort, colonneValide)

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s %s %s`, table, alias, where)
	var totale int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("findIDsCustomOrder count [%s]: %w", table, err)
	}

	limitClause, limitArgs := buildLimitOffset(limit, offset, argIdx)
	allArgs := append(args, limitArgs...)

	query := fmt.Sprintf(
		`SELECT %s.id FROM %s %s %s %s %s`,
		alias, table, alias, where, order, limitClause,
	)

	rows, err := r.db.QueryContext(ctx, query, allArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("findIDsCustomOrder query [%s]: %w", table, err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, 0, err
		}
		ids = append(ids, id)
	}

	return ids, totale, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func getLimitOffset(req ricerca.ContestoRicerca) (int, int) {
	limit := -1
	if req.Limit != nil {
		limit = *req.Limit
	}
	offset := 0
	if req.Offset != nil {
		offset = *req.Offset
	}
	return limit, offset
}

func getCondizione(req ricerca.ContestoRicerca) string {
	if req.Condizione != nil {
		return *req.Condizione
	}
	return "and"
}

func buildWhere(
	perimetro []ricerca.CampoRicerca,
	condizione string,
	colonneValide map[string]string,
) (string, []interface{}, int) {
	if len(perimetro) == 0 {
		return "", nil, 1
	}

	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	for _, campo := range perimetro {
		colonna, ok := colonneValide[campo.NomeAttributo]
		if !ok {
			continue
		}
		conditions = append(conditions,
			fmt.Sprintf("CAST(%s AS TEXT) ~* $%d", colonna, argIdx))
		args = append(args, campo.ParolaChiave)
		argIdx++
	}

	if len(conditions) == 0 {
		return "", nil, 1
	}

	op := "AND"
	if condizione == "or" {
		op = "OR"
	}

	return "WHERE " + strings.Join(conditions, " "+op+" "), args, argIdx
}

func buildLimitOffset(limit, offset int, argIdx int) (string, []interface{}) {
	if limit <= 0 {
		return fmt.Sprintf("OFFSET $%d", argIdx), []interface{}{offset}
	}
	return fmt.Sprintf("LIMIT $%d OFFSET $%d", argIdx, argIdx+1),
		[]interface{}{limit, offset}
}

func buildOrder(
	colonnaDefault string,
	ordinaPerCampo *string,
	sort *string,
	colonneValide map[string]string,
) string {
	colonna := colonnaDefault
	if ordinaPerCampo != nil {
		if mappata, ok := colonneValide[*ordinaPerCampo]; ok {
			colonna = mappata
		}
	}
	direction := "ASC"
	if sort != nil && *sort == "desc" {
		direction = "DESC"
	}
	return fmt.Sprintf("ORDER BY %s %s", colonna, direction)
}