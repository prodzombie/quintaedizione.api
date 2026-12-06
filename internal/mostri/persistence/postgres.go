package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/common/effetti"
	"quintaedizione.api/internal/common/tratto"
	"quintaedizione.api/internal/mostri"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) mostri.Repository {
	return &postgresRepository{db: db}
}

// ---------------------------------------------------------------------------
// FindAll
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindAll(ctx context.Context, filtri mostri.FiltriMostri) ([]mostri.Mostro, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if filtri.Nome != nil && *filtri.Nome != "" {
		conditions = append(conditions,
			fmt.Sprintf("LOWER(m.nome) LIKE LOWER($%d)", argIdx))
		args = append(args, "%"+*filtri.Nome+"%")
		argIdx++
	}

	if filtri.TipoCreatura != nil && *filtri.TipoCreatura != "" {
		conditions = append(conditions,
			fmt.Sprintf("m.tipo_creatura = $%d", argIdx))
		args = append(args, *filtri.TipoCreatura)
		argIdx++
	}

	// habitat: dalla tabella curata a mano (l'SRD non li dà)
	if filtri.Habitat != nil && *filtri.Habitat != "" {
		conditions = append(conditions,
			fmt.Sprintf("EXISTS (SELECT 1 FROM mostri_habitat mh WHERE mh.id_mostro = m.id AND mh.id_habitat = $%d)", argIdx))
		args = append(args, *filtri.Habitat)
		argIdx++
	}

	if filtri.GradoSfida != nil {
		conditions = append(conditions,
			fmt.Sprintf("m.grado_sfida = $%d", argIdx))
		args = append(args, *filtri.GradoSfida)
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
			fmt.Sprintf("m.doc_riferimento IN (%s)",
				strings.Join(placeholders, ",")))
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
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM mostri m %s`, where)
	var totale int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("FindAll count: %w", err)
	}

	// Query principale
	query := fmt.Sprintf(`
		SELECT
			m.id, m.nome, m.descrizione, m.doc_riferimento,
			m.taglia, m.allineamento, m.tipo_creatura, m.sotto_tipo,
			m.classe_armatura, m.modificatore_iniziativa,
			m.grado_sfida, m.bonus_competenza, m.azioni_leggendarie, m.linguaggi,
			m.punti_ferita, m.punti_ferita_formula, m.equipaggiamento,
			m.incantesimi, m.dettaglio_taglia, m.classe_armatura_formula
		FROM mostri m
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

	var lista []mostri.Mostro
	for rows.Next() {
		m, err := r.scanMostro(rows)
		if err != nil {
			return nil, 0, err
		}

		if err := r.loadRelazioni(ctx, m); err != nil {
			return nil, 0, err
		}

		lista = append(lista, *m)
	}

	return lista, totale, nil
}

// ---------------------------------------------------------------------------
// FindByID
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindByID(ctx context.Context, id string) (*mostri.Mostro, error) {
	query := `
		SELECT
			m.id, m.nome, m.descrizione, m.doc_riferimento,
			m.taglia, m.allineamento, m.tipo_creatura, m.sotto_tipo,
			m.classe_armatura, m.modificatore_iniziativa,
			m.grado_sfida, m.bonus_competenza, m.azioni_leggendarie, m.linguaggi,
			m.punti_ferita, m.punti_ferita_formula, m.equipaggiamento,
			m.incantesimi, m.dettaglio_taglia, m.classe_armatura_formula
		FROM mostri m
		WHERE m.id = $1
	`

	row := r.db.QueryRowContext(ctx, query, id)
	m, err := r.scanMostro(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindByID: %w", err)
	}

	if err := r.loadRelazioni(ctx, m); err != nil {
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

func (r *postgresRepository) scanMostro(s scanner) (*mostri.Mostro, error) {
	var m mostri.Mostro
	var descrizione, allineamento, sottoTipo sql.NullString
	var dettaglioTaglia, classeArmaturaFormula sql.NullString
	var azioniLeggendarieJSON []byte
	var linguaggiJSON []byte
	var puntiFerita sql.NullInt64
	var puntiFeritaFormula sql.NullString
	var equipaggiamentoJSON []byte
	var incantesimiJSON []byte

	err := s.Scan(
		&m.ID,
		&m.Nome,
		&descrizione,
		&m.DocumentazioneRiferimento,
		&m.Taglia,
		&allineamento,
		&m.TipoCreatura,
		&sottoTipo,
		&m.ClasseArmatura,
		&m.ModificatoreIniziativa,
		&m.GradoSfida,
		&m.BonusCompetenza,
		&azioniLeggendarieJSON,
		&linguaggiJSON,
		&puntiFerita,
		&puntiFeritaFormula,
		&equipaggiamentoJSON,
		&incantesimiJSON,
		&dettaglioTaglia,
		&classeArmaturaFormula,
	)
	if err != nil {
		return nil, err
	}
	if dettaglioTaglia.Valid {
		m.DettaglioTaglia = &dettaglioTaglia.String
	}
	if classeArmaturaFormula.Valid {
		m.ClasseArmaturaFormula = &classeArmaturaFormula.String
	}
	if incantesimiJSON != nil {
		if err := json.Unmarshal(incantesimiJSON, &m.Incantesimi); err != nil {
			return nil, fmt.Errorf("scanMostro incantesimi: %w", err)
		}
	}

	if puntiFerita.Valid {
		v := int(puntiFerita.Int64)
		m.PuntiFerita = &v
	}
	if puntiFeritaFormula.Valid {
		m.PuntiFeritaFormula = &puntiFeritaFormula.String
		m.DadiPuntiFerita = mostri.DadiDaFormula(puntiFeritaFormula.String)
	}
	if equipaggiamentoJSON != nil {
		if err := json.Unmarshal(equipaggiamentoJSON, &m.Equipaggiamento); err != nil {
			return nil, fmt.Errorf("scanMostro equipaggiamento: %w", err)
		}
	}

	if descrizione.Valid {
		m.Descrizione = &descrizione.String
	}
	if allineamento.Valid {
		a := common.Allineamento(allineamento.String)
		m.Allineamento = &a
	}
	if sottoTipo.Valid {
		m.SottoTipo = &sottoTipo.String
	}

	if linguaggiJSON != nil {
		var lingo []mostri.LinguaRef
		if err := json.Unmarshal(linguaggiJSON, &lingo); err != nil {
			return nil, fmt.Errorf("scanMostro linguaggi: %w", err)
		}
		m.Linguaggi = &lingo
	}

	if azioniLeggendarieJSON != nil {
		var al mostri.AzioniLeggendarie
		if err := json.Unmarshal(azioniLeggendarieJSON, &al); err != nil {
			return nil, fmt.Errorf("scanMostro azioni_leggendarie: %w", err)
		}
		m.AzioniLeggendarie = &al
	}

	return &m, nil
}

// ---------------------------------------------------------------------------
// Helper: carica tutte le relazioni
// ---------------------------------------------------------------------------

func (r *postgresRepository) loadRelazioni(ctx context.Context, m *mostri.Mostro) error {
	var err error

	if m.Velocità, err = r.loadVelocita(ctx, m.ID); err != nil {
		return err
	}
	if m.Caratteristiche, err = r.loadCaratteristiche(ctx, m.ID); err != nil {
		return err
	}
	if m.Abilità, err = r.loadAbilita(ctx, m.ID); err != nil {
		return err
	}
	if m.Resistenze, err = r.loadDifese(ctx, m.ID, "Resistenza"); err != nil {
		return err
	}
	if m.Immunità, err = r.loadDifese(ctx, m.ID, "Immunità"); err != nil {
		return err
	}
	if m.Vulnerabilità, err = r.loadDifese(ctx, m.ID, "Vulnerabilità"); err != nil {
		return err
	}
	if m.Sensi, err = r.loadSensi(ctx, m.ID); err != nil {
		return err
	}

	if m.PuntiEsperienza, err = r.loadPuntiEsperienza(ctx, m.ID); err != nil {
		return err
	}
	if m.Tratti, err = r.loadTratti(ctx, m.ID); err != nil {
		return err
	}
	if m.Attacchi, err = r.loadAttacchi(ctx, m.ID); err != nil {
		return err
	}
	if m.Azioni, err = r.loadAzioni(ctx, m.ID); err != nil {
		return err
	}
	if m.Risorse, err = r.loadRisorse(ctx, m.ID); err != nil {
		return err
	}
	if m.Habitat, err = r.loadHabitat(ctx, m.ID); err != nil {
		return err
	}

	return nil
}

// loadHabitat: gli habitat del mostro (tabella mostri_habitat, curata a mano:
// l'SRD non li dà); nil se non ne ha, e la proprietà resta assente
func (r *postgresRepository) loadHabitat(ctx context.Context, id string) ([]mostri.RiferimentoHabitat, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT h.id, h.nome FROM mostri_habitat mh JOIN habitat h ON h.id = mh.id_habitat
		 WHERE mh.id_mostro = $1 ORDER BY h.id = 'habitat-qualsiasi', h.nome`, id)
	if err != nil {
		return nil, fmt.Errorf("loadHabitat: %w", err)
	}
	defer rows.Close()

	var result []mostri.RiferimentoHabitat
	for rows.Next() {
		var h mostri.RiferimentoHabitat
		var nome string
		if err := rows.Scan(&h.IDHabitat, &nome); err != nil {
			return nil, err
		}
		h.Nome = &nome
		result = append(result, h)
	}
	return result, rows.Err()
}

func (r *postgresRepository) loadVelocita(ctx context.Context, id string) ([]common.Velocita, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT tipo, valore, unita_di_misura FROM mostri_velocita WHERE id_mostro = $1 ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("loadVelocita: %w", err)
	}
	defer rows.Close()

	var result []common.Velocita
	for rows.Next() {
		var v common.Velocita
		if err := rows.Scan(&v.Tipo, &v.Valore, &v.UnitaDiMisura); err != nil {
			return nil, err
		}
		result = append(result, v)
	}

	if result == nil {
		result = []common.Velocita{}
	}
	return result, nil
}

func (r *postgresRepository) loadCaratteristiche(ctx context.Context, id string) ([]mostri.Caratteristica, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT caratteristica, valore, modificatore, tiro_salvezza FROM mostri_caratteristiche WHERE id_mostro = $1 ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("loadCaratteristiche: %w", err)
	}
	defer rows.Close()

	var result []mostri.Caratteristica
	for rows.Next() {
		var c mostri.Caratteristica
		var ts sql.NullInt64
		if err := rows.Scan(&c.Caratteristica, &c.Valore, &c.Modificatore, &ts); err != nil {
			return nil, err
		}
		if ts.Valid {
			v := int(ts.Int64)
			c.TiroSalvezza = &v
		}
		result = append(result, c)
	}

	if result == nil {
		result = []mostri.Caratteristica{}
	}
	return result, nil
}

func (r *postgresRepository) loadAbilita(ctx context.Context, id string) ([]mostri.Abilita, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT abilita, modificatore FROM mostri_abilita WHERE id_mostro = $1 ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("loadAbilita: %w", err)
	}
	defer rows.Close()

	var result []mostri.Abilita
	for rows.Next() {
		var a mostri.Abilita
		if err := rows.Scan(&a.Abilita, &a.Modificatore); err != nil {
			return nil, err
		}
		result = append(result, a)
	}

	if result == nil {
		result = []mostri.Abilita{}
	}
	return result, nil
}

func (r *postgresRepository) loadDifese(ctx context.Context, id string, tipoDifesa string) ([]mostri.DifesaRef, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT categoria, tipo_danno, tipo_condizione FROM mostri_difese WHERE id_mostro = $1 AND tipo_difesa = $2 ORDER BY id`,
		id, tipoDifesa)
	if err != nil {
		return nil, fmt.Errorf("loadDifese(%s): %w", tipoDifesa, err)
	}
	defer rows.Close()

	var result []mostri.DifesaRef
	for rows.Next() {
		var d mostri.DifesaRef
		var tipoDanno *common.ElencoTipoDanno
		var tipoCondizione *common.ElencoCondizioni
		if err := rows.Scan(&d.Categoria, &tipoDanno, &tipoCondizione); err != nil {
			return nil, err
		}

		if tipoDanno != nil && tipoDanno.Valid() {
			d.TipoDanno = tipoDanno
		}

		if tipoCondizione != nil && tipoCondizione.Valid() {
			d.TipoCondizione = tipoCondizione
		}

		result = append(result, d)
	}

	if result == nil {
		result = []mostri.DifesaRef{}
	}
	return result, nil
}

func (r *postgresRepository) loadSensi(ctx context.Context, id string) ([]mostri.Senso, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT nome, descrizione, gittata_min, gittata_max, unita_misura FROM mostri_sensi WHERE id_mostro = $1 ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("loadSensi: %w", err)
	}
	defer rows.Close()

	var result []mostri.Senso
	for rows.Next() {
		var s mostri.Senso
		var descrizione sql.NullString
		var gMin, gMax sql.NullFloat64
		var uMisura sql.NullString

		if err := rows.Scan(&s.Nome, &descrizione, &gMin, &gMax, &uMisura); err != nil {
			return nil, err
		}
		if descrizione.Valid {
			s.Descrizione = &descrizione.String
		}
		// Un senso ha solo il raggio massimo ("scurovisione 18 m"): il minimo
		// nel seed è NULL. Chiedere entrambi lasciava fuori tutti i 309 raggi.
		if gMax.Valid {
			s.Gittata = &common.Gittata{
				DistanzaMinima:  float64(gMin.Float64),
				DistanzaMassima: float64(gMax.Float64),
				UnitaDiMisura:   uMisura.String,
			}
		}
		result = append(result, s)
	}

	if result == nil {
		result = []mostri.Senso{}
	}
	return result, nil
}

func (r *postgresRepository) loadPuntiEsperienza(ctx context.Context, id string) ([]mostri.PuntiEsperienza, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT valore, situazione FROM mostri_punti_esperienza WHERE id_mostro = $1 ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("loadPuntiEsperienza: %w", err)
	}
	defer rows.Close()

	var result []mostri.PuntiEsperienza
	for rows.Next() {
		var pe mostri.PuntiEsperienza
		var situazione sql.NullString
		if err := rows.Scan(&pe.Valore, &situazione); err != nil {
			return nil, err
		}
		if situazione.Valid {
			pe.Situazione = &situazione.String
		}
		result = append(result, pe)
	}

	if result == nil {
		result = []mostri.PuntiEsperienza{}
	}
	return result, nil
}

func (r *postgresRepository) loadTratti(ctx context.Context, id string) ([]tratto.Tratto, error) {
	query := fmt.Sprintf(`
        SELECT %s FROM tratti
        WHERE owner_type = 'Mostro' AND owner_id = $1
        ORDER BY id
    `, tratto.TrattoSelectColumns)

	rows, err := r.db.QueryContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("loadTratti: %w", err)
	}
	defer rows.Close()

	var result []tratto.Tratto
	for rows.Next() {
		row, err := tratto.ScanTrattoRow(rows)
		if err != nil {
			return nil, err
		}
		t, err := row.ToTratto()
		if err != nil {
			return nil, err
		}
		result = append(result, *t)
	}

	if result == nil {
		result = []tratto.Tratto{}
	}
	return result, nil
}

func (r *postgresRepository) loadAttacchi(ctx context.Context, id string) ([]effetti.Attacco, error) {
	rows, err := r.db.QueryContext(ctx, `
        SELECT id, nome, descrizione, tipo, tipo_di_azione,
            colpisce_automaticamente, ha_portata, tipo_competenza, bonus,
            gittata_min, gittata_max, unita_misura,
            forma_area_effetto, dimensione_area_effetto,
            caratteristica_associata, effetto_attacco, tipo_elemento,
            portata, consumo_risorsa, effetti_al_colpo, danno_alternativo
        FROM mostri_attacchi
        WHERE id_mostro = $1
        ORDER BY id
    `, id)
	if err != nil {
		return nil, fmt.Errorf("loadAttacchi: %w", err)
	}
	defer rows.Close()

	var result []effetti.Attacco
	for rows.Next() {
		var a effetti.Attacco
		var descrizione, tipoDiAzione, tipoCompetenza sql.NullString
		var carAssociata, formaArea sql.NullString
		var bonus sql.NullInt64
		var gMin, gMax sql.NullFloat64
		var uMisura sql.NullString
		var dimAreaJSON []byte
		var effettoAttacco effetti.EffettoAttaccoJSONB // ← oneOf Danno[]|TiroSalvezzaEffetto
		var portataJSON, consumoJSON, alColpoJSON, alternativoJSON []byte

		err := rows.Scan(
			&a.ID, &a.Nome, &descrizione, &a.Tipo, &tipoDiAzione,
			&a.ColpisceAutomaticamente, &a.HaPortata, &tipoCompetenza, &bonus,
			&gMin, &gMax, &uMisura,
			&formaArea, &dimAreaJSON,
			&carAssociata, &effettoAttacco, &a.TipoElemento,
			&portataJSON, &consumoJSON, &alColpoJSON, &alternativoJSON,
		)
		if err != nil {
			return nil, err
		}
		if err := unmarshalJSONB(map[string]jsonbCampo{
			"portata":           {portataJSON, &a.Portata},
			"consumo_risorsa":   {consumoJSON, &a.ConsumoRisorsa},
			"effetti_al_colpo":  {alColpoJSON, &a.EffettiAlColpo},
			"danno_alternativo": {alternativoJSON, &a.DannoAlternativo},
		}); err != nil {
			return nil, fmt.Errorf("loadAttacchi %s: %w", a.ID, err)
		}

		// Campi nullable
		if descrizione.Valid {
			a.Descrizione = &descrizione.String
		}
		if tipoDiAzione.Valid {
			ta := effetti.TipoAzioneAttacco(tipoDiAzione.String)
			a.TipoDiAzione = &ta
		}
		if tipoCompetenza.Valid {
			tc := effetti.TipoCompetenza(tipoCompetenza.String)
			a.TipoCompetenza = &tc
		}
		if bonus.Valid {
			v := int32(bonus.Int64)
			a.Bonus = &v
		}
		if gMin.Valid && gMax.Valid {
			a.Gittata = &common.Gittata{
				DistanzaMinima:  float64(gMin.Float64),
				DistanzaMassima: float64(gMax.Float64),
				UnitaDiMisura:   uMisura.String,
			}
		}
		if formaArea.Valid {
			fa := effetti.TipoAreaEffetto(formaArea.String)
			a.FormaAreaEffetto = &fa
		}
		if dimAreaJSON != nil {
			var dim common.Misura
			json.Unmarshal(dimAreaJSON, &dim)
			a.DimensioneAreaEffetto = &dim
		}
		if carAssociata.Valid {
			ca := common.Caratteristica(carAssociata.String)
			a.CaratteristicaAssociata = &ca
		}

		if effettoAttacco.Danni != nil || effettoAttacco.TiroSalvezza != nil {
			a.EffettoAttacco = &effettoAttacco
		}

		result = append(result, a)
	}

	if result == nil {
		result = []effetti.Attacco{}
	}
	return result, nil
}

func (r *postgresRepository) loadAzioni(ctx context.Context, id string) ([]mostri.Azione, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, nome, descrizione, tipo_azione, tiro, tipo_elemento,
		        consumo_risorsa, multiattacco
		 FROM mostri_azioni WHERE id_mostro = $1 ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("loadAzioni: %w", err)
	}
	defer rows.Close()

	var result []mostri.Azione
	for rows.Next() {
		var a mostri.Azione
		var descrizione, tipoAzione sql.NullString
		var tiroJSON, consumoJSON, multiJSON []byte

		if err := rows.Scan(&a.ID, &a.Nome, &descrizione, &tipoAzione, &tiroJSON, &a.TipoElemento,
			&consumoJSON, &multiJSON); err != nil {
			return nil, err
		}
		if err := unmarshalJSONB(map[string]jsonbCampo{
			"consumo_risorsa": {consumoJSON, &a.ConsumoRisorsa},
			"multiattacco":    {multiJSON, &a.Multiattacco},
		}); err != nil {
			return nil, fmt.Errorf("loadAzioni %s: %w", a.ID, err)
		}
		if descrizione.Valid {
			a.Descrizione = &descrizione.String
		}
		if tipoAzione.Valid {
			a.TipoAzione = &tipoAzione.String
		}
		if tiroJSON != nil {
			var t mostri.TiroAzione
			json.Unmarshal(tiroJSON, &t)
			a.Tiro = &t
		}
		result = append(result, a)
	}

	if result == nil {
		result = []mostri.Azione{}
	}
	return result, nil
}

func (r *postgresRepository) loadRisorse(ctx context.Context, id string) ([]common.Risorsa, error) {
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT %s FROM mostri_risorse WHERE id_mostro = $1 ORDER BY id
	`, common.RisorsaSelectColumns), id)
	if err != nil {
		return nil, fmt.Errorf("loadRisorse: %w", err)
	}
	defer rows.Close()

	var result []common.Risorsa
	for rows.Next() {
		res, err := common.ScanRisorsa(rows)
		if err != nil {
			return nil, fmt.Errorf("loadRisorse: %w", err)
		}
		result = append(result, *res)
	}

	if result == nil {
		result = []common.Risorsa{}
	}
	return result, nil
}

// jsonbCampo è una colonna jsonb letta come []byte con la destinazione in
// cui decodificarla.
type jsonbCampo struct {
	dati []byte
	dest interface{}
}

// unmarshalJSONB decodifica le colonne jsonb non nulle nelle rispettive
// destinazioni; una colonna NULL lascia la destinazione al valore zero.
func unmarshalJSONB(campi map[string]jsonbCampo) error {
	for nome, c := range campi {
		if c.dati == nil {
			continue
		}
		if err := json.Unmarshal(c.dati, c.dest); err != nil {
			return fmt.Errorf("%s: %w", nome, err)
		}
	}
	return nil
}
