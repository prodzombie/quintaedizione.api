package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/oggetti"
)

// PostgresRepository è l'implementazione PostgreSQL del Repository.
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository crea una nuova istanza del repository PostgreSQL.
func NewPostgresRepository(db *sql.DB) oggetti.Repository {
	return &PostgresRepository{db: db}
}

// ---------------------------------------------------------------------------
// GetOggetti — Lista paginata
// ---------------------------------------------------------------------------

// GetOggetti esegue una query sulla tabella principale `oggetti` con i filtri
// forniti. Restituisce solo i campi comuni (senza sotto-tipo) per efficienza.
func (r *PostgresRepository) GetOggetti(ctx context.Context, filters oggetti.OggettiFilters) ([]oggetti.Oggetto, int, error) {
	var (
		whereClauses []string
		args         []interface{}
		argIndex     = 1
	)

	// Costruzione dinamica della clausola WHERE
	if filters.Nome != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("o.nome ILIKE $%d", argIndex))
		args = append(args, "%"+*filters.Nome+"%")
		argIndex++
	}

	if filters.Tipo != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("o.tipo_oggetto = $%d", argIndex))
		args = append(args, string(*filters.Tipo))
		argIndex++
	}

	if filters.DocumentazioneDiRiferimento != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("o.doc_riferimento = $%d", argIndex))
		args = append(args, *filters.DocumentazioneDiRiferimento)
		argIndex++
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// Ordinamento
	orderSQL := "ORDER BY o.nome ASC"

	if filters.Sort != nil && *filters.Sort == "desc" {
		orderSQL = "ORDER BY o.nome DESC"
	}

	// Query per il conteggio totale
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM oggetti o %s", whereSQL)
	var totale int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale)
	if err != nil {
		return nil, 0, oggetti.ErrInternal("errore nel conteggio degli oggetti")
	}

	// Query principale con paginazione
	dataQuery := fmt.Sprintf(`
		SELECT o.id, o.nome, o.descrizione, o.tipo_oggetto, o.quantita,
		       o.rarita, o.doc_riferimento
		FROM oggetti o
		%s
		%s
		LIMIT $%d OFFSET $%d
	`, whereSQL, orderSQL, argIndex, argIndex+1)

	args = append(args, filters.Limit, filters.Offset)

	rows, err := r.db.QueryContext(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, oggetti.ErrInternal("errore nella query degli oggetti")
	}
	defer rows.Close()

	var risultati []oggetti.Oggetto
	for rows.Next() {
		var o oggetti.Oggetto
		var descrizione, docRif sql.NullString

		err := rows.Scan(
			&o.ID, &o.Nome, &descrizione, &o.TipoOggetto,
			&o.Quantita, &o.Rarita, &docRif,
		)
		if err != nil {
			return nil, 0, oggetti.ErrInternal("errore nella scansione dei risultati")
		}

		if descrizione.Valid {
			o.Descrizione = descrizione.String
		}
		if docRif.Valid {
			o.DocRiferimento = docRif.String
		}

		risultati = append(risultati, o)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, oggetti.ErrInternal("errore nell'iterazione dei risultati")
	}

	return risultati, totale, nil
}

// ---------------------------------------------------------------------------
// GetOggettoByID — Dettaglio completo
// ---------------------------------------------------------------------------

// GetOggettoByID recupera l'oggetto dalla tabella principale, quindi in base
// al tipo_oggetto esegue la query secondaria sulla sotto-tabella appropriata.
func (r *PostgresRepository) GetOggettoByID(ctx context.Context, id string) (*oggetti.Oggetto, error) {
	// 1. Query sulla tabella principale
	query := `
		SELECT o.id, o.nome, o.descrizione, o.tipo_oggetto, o.quantita,
		       o.rarita, o.doc_riferimento, o.tabella
		FROM oggetti o
		WHERE o.id = $1
	`

	var o oggetti.Oggetto
	var descrizione, docRif sql.NullString
	var tabellaJSON []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&o.ID, &o.Nome, &descrizione, &o.TipoOggetto,
		&o.Quantita, &o.Rarita, &docRif, &tabellaJSON,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, oggetti.ErrInternal("errore nel recupero dell'oggetto")
	}

	if descrizione.Valid {
		o.Descrizione = descrizione.String
	}
	if docRif.Valid {
		o.DocRiferimento = docRif.String
	}
	if tabellaJSON != nil {
		o.Tabella = json.RawMessage(tabellaJSON)
	}

	// 2. Query sul sotto-tipo basata sul discriminatore
	if err := r.loadProprieta(ctx, &o); err != nil {
		return nil, err
	}

	// 3. Query sulle proprietà magiche (se presenti)
	if err := r.loadProprietaMagiche(ctx, &o); err != nil {
		return nil, err
	}

	return &o, nil
}

// ---------------------------------------------------------------------------
// Caricamento sotto-tipi (pattern discriminator)
// ---------------------------------------------------------------------------

// loadProprieta carica le proprietà specifiche in base al TipoOggetto.
func (r *PostgresRepository) loadProprieta(ctx context.Context, o *oggetti.Oggetto) error {
	switch o.TipoOggetto {
	case oggetti.TipoOggettoArma:
		return r.loadArma(ctx, o)
	case oggetti.TipoOggettoArmatura:
		return r.loadArmatura(ctx, o)
	case oggetti.TipoOggettoUtensile:
		return r.loadUtensile(ctx, o)
	case oggetti.TipoOggettoAttrezzaturaAvventuriero:
		return r.loadAttrezzaturaAvventuriero(ctx, o)
	case oggetti.TipoOggettoFocusIncantesimo:
		return r.loadFocusIncantesimo(ctx, o)
	case oggetti.TipoOggettoCiboBevandeAlloggio:
		return r.loadCiboBevandeAlloggio(ctx, o)
	case oggetti.TipoOggettoCavalcaturaVeicolo:
		return r.loadCavalcaturaVeicolo(ctx, o)
	default:
		return nil
	}
}

// loadArma carica i dati specifici dell'arma e le sue relazioni.
func (r *PostgresRepository) loadArma(ctx context.Context, o *oggetti.Oggetto) error {
	arma := &oggetti.Arma{}

	query := `
		SELECT a.id, a.categoria, a.tipo, a.mani_occupate,
		       a.peso_valore, a.peso_unita, a.id_maestria,
		       a.costo_quantita, a.costo_tipo_moneta, a.costo_valore_oro
		FROM armi a
		WHERE a.id = $1
	`

	var pesoValore sql.NullFloat64
	var pesoUnita, idMaestria sql.NullString
	var costoQuantita sql.NullInt64
	var costoTipoMoneta sql.NullString
	var costoValoreOro sql.NullFloat64

	err := r.db.QueryRowContext(ctx, query, o.ID).Scan(
		&arma.ID, &arma.Categoria, &arma.Tipo, &arma.ManiOccupate,
		&pesoValore, &pesoUnita, &idMaestria,
		&costoQuantita, &costoTipoMoneta, &costoValoreOro,
	)
	// un'arma magica non ha statistiche proprie: sono quelle del suo oggetto
	// base (proprietà-magiche.oggetti-base), e il blocco non c'è
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return oggetti.ErrInternal("errore nel caricamento dati arma")
	}

	if pesoValore.Valid && pesoUnita.Valid {
		arma.Peso = &oggetti.Peso{Valore: pesoValore.Float64, Unita: pesoUnita.String}
	}
	if idMaestria.Valid {
		arma.IDMaestria = idMaestria.String
	}
	if costoQuantita.Valid {
		arma.Costo = &oggetti.Costo{
			Quantita:   int(costoQuantita.Int64),
			TipoMoneta: costoTipoMoneta.String,
			ValoreOro:  costoValoreOro.Float64,
		}
	}

	arma.Nome = o.Nome
	arma.Descrizione = o.Descrizione
	arma.DocRiferimento = o.DocRiferimento
	arma.TipoOggetto = o.TipoOggetto

	// Caricamento danni
	dannoRows, err := r.db.QueryContext(ctx, `
		SELECT id, tipo_danno, numero_dadi, tipo_dado, caratteristica_associata, bonus
		FROM armi_danno WHERE id_arma = $1
	`, o.ID)
	if err == nil {
		defer dannoRows.Close()
		for dannoRows.Next() {
			var d oggetti.Danno
			var carAss, tipoDado sql.NullString
			var numeroDadi, bonus sql.NullInt64
			if err := dannoRows.Scan(&d.ID, &d.TipoDanno, &numeroDadi, &tipoDado, &carAss, &bonus); err == nil {
				if carAss.Valid {
					d.CaratteristicaAssociata = carAss.String
				}
				if numeroDadi.Valid {
					n := int(numeroDadi.Int64)
					d.NumeroDadi = &n
				}
				d.TipoDado = tipoDado.String
				if bonus.Valid {
					n := int(bonus.Int64)
					d.Bonus = &n
				}
				arma.Danno = append(arma.Danno, d)
			}
		}
	}

	// Caricamento proprietà arma
	propRows, err := r.db.QueryContext(ctx, `
		SELECT id, nome_proprieta, descrizione
		FROM armi_proprieta WHERE id_arma = $1
	`, o.ID)
	if err == nil {
		defer propRows.Close()
		for propRows.Next() {
			var p oggetti.ProprietaArma
			var desc sql.NullString
			if err := propRows.Scan(&p.ID, &p.NomeProprieta, &desc); err == nil {
				if desc.Valid {
					p.Descrizione = desc.String
				}
				arma.Proprieta = append(arma.Proprieta, p)
			}
		}
	}

	// Caricamento azioni (JSONB)
	azioniRows, err := r.db.QueryContext(ctx, `
		SELECT id, proprieta_arma, attacco_json
		FROM armi_azioni WHERE id_arma = $1
	`, o.ID)
	if err == nil {
		defer azioniRows.Close()
		for azioniRows.Next() {
			var a oggetti.AzioneArma
			var propArma sql.NullString
			var attaccoJSON []byte
			if err := azioniRows.Scan(&a.ID, &propArma, &attaccoJSON); err == nil {
				if propArma.Valid {
					a.ProprietaArma = propArma.String
				}
				a.Attacco = json.RawMessage(attaccoJSON)
				arma.Azioni = append(arma.Azioni, a)
			}
		}
	}

	o.Proprieta.Arma = arma
	return nil
}

// loadArmatura carica i dati specifici dell'armatura.
func (r *PostgresRepository) loadArmatura(ctx context.Context, o *oggetti.Oggetto) error {
	armatura := &oggetti.Armatura{}

	query := `
		SELECT a.id, a.categoria, a.mani_occupate,
		       a.ca_valore, a.ca_bonus_caratteristica,
		       a.ca_forza_richiesta, a.ca_svantaggio_stealth,
		       a.peso_valore, a.peso_unita,
		       a.costo_quantita, a.costo_tipo_moneta, a.costo_valore_oro
		FROM armature a
		WHERE a.id = $1
	`

	var caBonusChar sql.NullString
	var caForzaRichiesta sql.NullInt64
	var pesoValore sql.NullFloat64
	var pesoUnita sql.NullString
	var costoQuantita sql.NullInt64
	var costoTipoMoneta sql.NullString
	var costoValoreOro sql.NullFloat64

	err := r.db.QueryRowContext(ctx, query, o.ID).Scan(
		&armatura.ID, &armatura.Categoria, &armatura.ManiOccupate,
		&armatura.ClasseArmatura.Valore, &caBonusChar,
		&caForzaRichiesta, &armatura.ClasseArmatura.SvantaggioStealth,
		&pesoValore, &pesoUnita,
		&costoQuantita, &costoTipoMoneta, &costoValoreOro,
	)
	// come per le armi: un'armatura magica prende le statistiche dal suo
	// oggetto base
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return oggetti.ErrInternal("errore nel caricamento dati armatura")
	}

	if caBonusChar.Valid {
		armatura.ClasseArmatura.BonusCaratteristica = caBonusChar.String
	}
	if caForzaRichiesta.Valid {
		armatura.ClasseArmatura.ValoreForzaRichiesto = int(caForzaRichiesta.Int64)
	}
	if pesoValore.Valid && pesoUnita.Valid {
		armatura.Peso = &oggetti.Peso{Valore: pesoValore.Float64, Unita: pesoUnita.String}
	}
	if costoQuantita.Valid {
		armatura.Costo = &oggetti.Costo{
			Quantita:   int(costoQuantita.Int64),
			TipoMoneta: costoTipoMoneta.String,
			ValoreOro:  costoValoreOro.Float64,
		}
	}

	armatura.Nome = o.Nome
	armatura.Descrizione = o.Descrizione
	armatura.DocRiferimento = o.DocRiferimento
	armatura.TipoOggetto = o.TipoOggetto

	o.Proprieta.Armatura = armatura
	return nil
}

// loadUtensile carica i dati specifici dell'utensile e le sue tabelle correlate.
func (r *PostgresRepository) loadUtensile(ctx context.Context, o *oggetti.Oggetto) error {
	utensile := &oggetti.Utensile{}

	query := `
		SELECT u.id, u.competenza, u.caratteristica_associata,
		       u.peso_valore, u.peso_unita,
		       u.costo_quantita, u.costo_tipo_moneta, u.costo_valore_oro
		FROM utensili u
		WHERE u.id = $1
	`

	var competenza, carAss sql.NullString
	var pesoValore sql.NullFloat64
	var pesoUnita sql.NullString
	var costoQuantita sql.NullInt64
	var costoTipoMoneta sql.NullString
	var costoValoreOro sql.NullFloat64

	err := r.db.QueryRowContext(ctx, query, o.ID).Scan(
		&utensile.ID, &competenza, &carAss,
		&pesoValore, &pesoUnita,
		&costoQuantita, &costoTipoMoneta, &costoValoreOro,
	)
	if err != nil && err != sql.ErrNoRows {
		return oggetti.ErrInternal("errore nel caricamento dati utensile")
	}

	if competenza.Valid {
		utensile.Competenza = competenza.String
	}
	if carAss.Valid {
		utensile.CaratteristicaAssociata = carAss.String
	}
	if pesoValore.Valid && pesoUnita.Valid {
		utensile.Peso = &oggetti.Peso{Valore: pesoValore.Float64, Unita: pesoUnita.String}
	}
	if costoQuantita.Valid {
		utensile.Costo = &oggetti.Costo{
			Quantita:   int(costoQuantita.Int64),
			TipoMoneta: costoTipoMoneta.String,
			ValoreOro:  costoValoreOro.Float64,
		}
	}

	utensile.Nome = o.Nome
	utensile.Descrizione = o.Descrizione
	utensile.DocRiferimento = o.DocRiferimento
	utensile.TipoOggetto = o.TipoOggetto

	// Caricamento utilizzi
	utilizzoRows, err := r.db.QueryContext(ctx, `
		SELECT id, descrizione, classe_difficolta
		FROM utensili_utilizzo WHERE id_utensile = $1
	`, o.ID)
	if err == nil {
		defer utilizzoRows.Close()
		for utilizzoRows.Next() {
			var u oggetti.Utilizzo
			if err := utilizzoRows.Scan(&u.ID, &u.Descrizione, &u.ClasseDifficolta); err == nil {
				utensile.Utilizzo = append(utensile.Utilizzo, u)
			}
		}
	}

	// Caricamento tipi di creazione
	creazioneRows, err := r.db.QueryContext(ctx, `
		SELECT id, tipo_creazione
		FROM utensili_tipo_creazione WHERE id_utensile = $1
	`, o.ID)
	if err == nil {
		defer creazioneRows.Close()
		for creazioneRows.Next() {
			var tc oggetti.TipoDiCreazione
			if err := creazioneRows.Scan(&tc.ID, &tc.TipoCreazione); err == nil {
				utensile.TipoDiCreazione = append(utensile.TipoDiCreazione, tc)
			}
		}
	}

	// Caricamento varianti
	variantiRows, err := r.db.QueryContext(ctx, `
		SELECT id, id_oggetto_variante
		FROM utensili_varianti WHERE id_utensile = $1
	`, o.ID)
	if err == nil {
		defer variantiRows.Close()
		for variantiRows.Next() {
			var v oggetti.VarianteUtensile
			if err := variantiRows.Scan(&v.ID, &v.IDOggettoVariante); err == nil {
				utensile.Varianti = append(utensile.Varianti, v)
			}
		}
	}

	o.Proprieta.Utensile = utensile
	return nil
}

// loadAttrezzaturaAvventuriero carica i dati dell'attrezzatura e le variazioni.
func (r *PostgresRepository) loadAttrezzaturaAvventuriero(ctx context.Context, o *oggetti.Oggetto) error {
	attr := &oggetti.AttrezzaturaAvventuriero{}

	query := `
		SELECT a.id, a.consumabile, a.peso_valore, a.peso_unita,
		       a.costo_quantita, a.costo_tipo_moneta, a.costo_valore_oro
		FROM attrezzature_avventuriero a
		WHERE a.id = $1
	`

	var pesoValore sql.NullFloat64
	var pesoUnita sql.NullString
	var costoQuantita sql.NullInt64
	var costoTipoMoneta sql.NullString
	var costoValoreOro sql.NullFloat64

	err := r.db.QueryRowContext(ctx, query, o.ID).Scan(
		&attr.ID, &attr.Consumabile, &pesoValore, &pesoUnita,
		&costoQuantita, &costoTipoMoneta, &costoValoreOro,
	)
	if err != nil && err != sql.ErrNoRows {
		return oggetti.ErrInternal("errore nel caricamento attrezzatura avventuriero")
	}

	if pesoValore.Valid && pesoUnita.Valid {
		attr.Peso = &oggetti.Peso{Valore: pesoValore.Float64, Unita: pesoUnita.String}
	}
	if costoQuantita.Valid {
		attr.Costo = &oggetti.Costo{
			Quantita:   int(costoQuantita.Int64),
			TipoMoneta: costoTipoMoneta.String,
			ValoreOro:  costoValoreOro.Float64,
		}
	}

	attr.Nome = o.Nome
	attr.Descrizione = o.Descrizione
	attr.DocRiferimento = o.DocRiferimento
	attr.TipoOggetto = o.TipoOggetto

	// Caricamento variazioni
	varRows, err := r.db.QueryContext(ctx, `
		SELECT id, nome, peso_valore, peso_unita,
		       costo_quantita, costo_tipo_moneta, costo_valore_oro, quantita
		FROM attrezzature_variazioni WHERE id_attrezzatura = $1
	`, o.ID)
	if err == nil {
		defer varRows.Close()
		for varRows.Next() {
			var v oggetti.VariazioneAttrezzatura
			var pv sql.NullFloat64
			var pu sql.NullString
			var cq sql.NullInt64
			var ctm sql.NullString
			var cvo sql.NullFloat64

			if err := varRows.Scan(&v.ID, &v.Nome, &pv, &pu, &cq, &ctm, &cvo, &v.Quantita); err == nil {
				if pv.Valid && pu.Valid {
					v.Peso = &oggetti.Peso{Valore: pv.Float64, Unita: pu.String}
				}
				if cq.Valid {
					v.Costo = &oggetti.Costo{
						Quantita:   int(cq.Int64),
						TipoMoneta: ctm.String,
						ValoreOro:  cvo.Float64,
					}
				}
				attr.Variazioni = append(attr.Variazioni, v)
			}
		}
	}

	o.Proprieta.AttrezzaturaAvventuriero = attr
	return nil
}

// loadFocusIncantesimo carica i dati del focus incantesimo.
func (r *PostgresRepository) loadFocusIncantesimo(ctx context.Context, o *oggetti.Oggetto) error {
	focus := &oggetti.FocusIncantesimo{}

	query := `
		SELECT f.id, f.costo_quantita, f.costo_tipo_moneta, f.costo_valore_oro,
		       f.peso_valore, f.peso_unita
		FROM focus_incantesimo f
		WHERE f.id = $1
	`

	var costoQuantita sql.NullInt64
	var costoTipoMoneta sql.NullString
	var costoValoreOro sql.NullFloat64
	var pesoValore sql.NullFloat64
	var pesoUnita sql.NullString

	err := r.db.QueryRowContext(ctx, query, o.ID).Scan(
		&focus.ID, &costoQuantita, &costoTipoMoneta, &costoValoreOro,
		&pesoValore, &pesoUnita,
	)
	if err != nil && err != sql.ErrNoRows {
		return oggetti.ErrInternal("errore nel caricamento focus incantesimo")
	}

	if costoQuantita.Valid {
		focus.Costo = &oggetti.Costo{
			Quantita:   int(costoQuantita.Int64),
			TipoMoneta: costoTipoMoneta.String,
			ValoreOro:  costoValoreOro.Float64,
		}
	}
	if pesoValore.Valid && pesoUnita.Valid {
		focus.Peso = &oggetti.Peso{Valore: pesoValore.Float64, Unita: pesoUnita.String}
	}

	focus.Nome = o.Nome
	focus.Descrizione = o.Descrizione
	focus.DocRiferimento = o.DocRiferimento
	focus.TipoOggetto = o.TipoOggetto

	// Classi associate
	classiRows, err := r.db.QueryContext(ctx, `
		SELECT id, id_classe FROM focus_incantesimo_classi WHERE id_focus = $1
	`, o.ID)
	if err == nil {
		defer classiRows.Close()
		for classiRows.Next() {
			var c oggetti.ClasseFocus
			if err := classiRows.Scan(&c.ID, &c.IDClasse); err == nil {
				focus.Classi = append(focus.Classi, c)
			}
		}
	}

	// Variazioni focus
	varRows, err := r.db.QueryContext(ctx, `
		SELECT id, id_oggetto FROM focus_incantesimo_variazioni WHERE id_focus = $1
	`, o.ID)
	if err == nil {
		defer varRows.Close()
		for varRows.Next() {
			var v oggetti.VariazioneFocus
			if err := varRows.Scan(&v.ID, &v.IDOggetto); err == nil {
				focus.Variazioni = append(focus.Variazioni, v)
			}
		}
	}

	o.Proprieta.FocusIncantesimo = focus
	return nil
}

// loadCiboBevandeAlloggio carica i dati di cibo, bevande e alloggi.
func (r *PostgresRepository) loadCiboBevandeAlloggio(ctx context.Context, o *oggetti.Oggetto) error {
	cba := &oggetti.CiboBevandeAlloggio{}

	query := `
		SELECT c.id, c.tipo, c.tipo_alloggio,
		       c.costo_quantita, c.costo_tipo_moneta, c.costo_valore_oro,
		       c.peso_valore, c.peso_unita
		FROM cibi_bevande_alloggi c
		WHERE c.id = $1
	`

	var tipo sql.NullString
	var tipoAlloggio sql.NullString
	var costoQuantita sql.NullInt64
	var costoTipoMoneta sql.NullString
	var costoValoreOro sql.NullFloat64
	var pesoValore sql.NullFloat64
	var pesoUnita sql.NullString

	err := r.db.QueryRowContext(ctx, query, o.ID).Scan(
		&cba.ID, &tipo, &tipoAlloggio,
		&costoQuantita, &costoTipoMoneta, &costoValoreOro,
		&pesoValore, &pesoUnita,
	)
	if err != nil && err != sql.ErrNoRows {
		return oggetti.ErrInternal("errore nel caricamento cibo/bevande/alloggio")
	}

	if tipo.Valid {
		cba.Tipo = tipo.String
	}
	if tipoAlloggio.Valid {
		cba.TipoAlloggio = &tipoAlloggio.String
	}
	if costoQuantita.Valid {
		cba.Costo = &oggetti.Costo{
			Quantita:   int(costoQuantita.Int64),
			TipoMoneta: costoTipoMoneta.String,
			ValoreOro:  costoValoreOro.Float64,
		}
	}
	if pesoValore.Valid && pesoUnita.Valid {
		cba.Peso = &oggetti.Peso{Valore: pesoValore.Float64, Unita: pesoUnita.String}
	}

	cba.Nome = o.Nome
	cba.Descrizione = o.Descrizione
	cba.DocRiferimento = o.DocRiferimento
	cba.TipoOggetto = o.TipoOggetto

	o.Proprieta.CiboBevandeAlloggio = cba
	return nil
}

// loadCavalcaturaVeicolo carica i dati di cavalcature e veicoli.
func (r *PostgresRepository) loadCavalcaturaVeicolo(ctx context.Context, o *oggetti.Oggetto) error {
	cv := &oggetti.CavalcaturaVeicolo{}

	query := `
		SELECT c.id, c.tipo, c.velocita, c.capacita_carico,
		       c.costo_quantita, c.costo_tipo_moneta, c.costo_valore_oro,
		       c.peso_valore, c.peso_unita,
		       c.equipaggio, c.passeggeri, c.classe_armatura, c.punti_ferita, c.soglia_danno
		FROM cavalcature_veicoli c
		WHERE c.id = $1
	`

	var tipo, velocita sql.NullString
	var capacitaCarico sql.NullFloat64
	var costoQuantita sql.NullInt64
	var costoTipoMoneta sql.NullString
	var costoValoreOro sql.NullFloat64
	var pesoValore sql.NullFloat64
	var pesoUnita sql.NullString
	var equipaggio, passeggeri, classeArmatura, puntiFerita, sogliaDanno sql.NullInt32

	err := r.db.QueryRowContext(ctx, query, o.ID).Scan(
		&cv.ID, &tipo, &velocita, &capacitaCarico,
		&costoQuantita, &costoTipoMoneta, &costoValoreOro,
		&pesoValore, &pesoUnita,
		&equipaggio, &passeggeri, &classeArmatura, &puntiFerita, &sogliaDanno,
	)
	if err != nil && err != sql.ErrNoRows {
		return oggetti.ErrInternal("errore nel caricamento cavalcatura/veicolo")
	}

	if tipo.Valid {
		cv.Tipo = tipo.String
	}
	if velocita.Valid {
		cv.Velocita = velocita.String
	}
	if capacitaCarico.Valid {
		cv.CapacitaCarico = capacitaCarico.Float64
	}
	if costoQuantita.Valid {
		cv.Costo = &oggetti.Costo{
			Quantita:   int(costoQuantita.Int64),
			TipoMoneta: costoTipoMoneta.String,
			ValoreOro:  costoValoreOro.Float64,
		}
	}
	if pesoValore.Valid && pesoUnita.Valid {
		cv.Peso = &oggetti.Peso{Valore: pesoValore.Float64, Unita: pesoUnita.String}
	}
	if equipaggio.Valid {
		v := int(equipaggio.Int32)
		cv.Equipaggio = &v
	}
	if passeggeri.Valid {
		v := int(passeggeri.Int32)
		cv.Passeggeri = &v
	}
	if classeArmatura.Valid {
		v := int(classeArmatura.Int32)
		cv.ClasseArmatura = &v
	}
	if puntiFerita.Valid {
		v := int(puntiFerita.Int32)
		cv.PuntiFerita = &v
	}
	if sogliaDanno.Valid {
		v := int(sogliaDanno.Int32)
		cv.SogliaDanno = &v
	}

	cv.Nome = o.Nome
	cv.Descrizione = o.Descrizione
	cv.DocRiferimento = o.DocRiferimento
	cv.TipoOggetto = o.TipoOggetto

	o.Proprieta.CavalcaturaVeicolo = cv
	return nil
}

// ---------------------------------------------------------------------------
// Caricamento proprietà magiche
// ---------------------------------------------------------------------------

// loadProprietaMagiche carica le proprietà magiche e gli effetti associati.
func (r *PostgresRepository) loadProprietaMagiche(ctx context.Context, o *oggetti.Oggetto) error {
	query := `
		SELECT id, richiede_sintonia, armonizzazione_prerequisiti, cariche,
			categoria, oggetto_base, oggetti_base
		FROM proprieta_magiche_oggetto
		WHERE id_oggetto = $1
	`

	var pm oggetti.ProprietaMagicheOggetto
	var armonPrer, categoria, oggettoBase sql.NullString
	var caricheJSON, oggettiBaseJSON []byte

	err := r.db.QueryRowContext(ctx, query, o.ID).Scan(
		&pm.ID, &pm.RichiedeSintonia, &armonPrer, &caricheJSON,
		&categoria, &oggettoBase, &oggettiBaseJSON,
	)
	if err == sql.ErrNoRows {
		return nil // Nessuna proprietà magica: non è un errore
	}
	if err != nil {
		return oggetti.ErrInternal("errore nel caricamento proprietà magiche")
	}

	if armonPrer.Valid {
		pm.ArmonizzazionePrerequisiti = armonPrer.String
	}
	if categoria.Valid {
		pm.Categoria = &categoria.String
	}
	if oggettoBase.Valid {
		pm.OggettoBase = &oggettoBase.String
	}
	if oggettiBaseJSON != nil {
		if err := json.Unmarshal(oggettiBaseJSON, &pm.OggettiBase); err != nil {
			return oggetti.ErrInternal("oggetti base non leggibili")
		}
	}
	if caricheJSON != nil {
		var cariche common.Risorsa
		if err := json.Unmarshal(caricheJSON, &cariche); err == nil {
			pm.Cariche = &cariche
		}
	}

	// Caricamento effetti magici
	effRows, err := r.db.QueryContext(ctx, `
		SELECT id, cariche_da_spendere, effetto_magico_tipo, effetto_magico_json
		FROM effetti_magici_oggetto
		WHERE id_proprieta_magiche = $1
		ORDER BY id
	`, pm.ID)
	if err == nil {
		defer effRows.Close()
		for effRows.Next() {
			var em oggetti.EffettoMagico
			var effJSON []byte
			// cariche_da_spendere può essere NULL: prima la Scan in un int
			// falliva e la riga veniva scartata in silenzio (effetti magici
			// mai restituiti)
			var cariche sql.NullInt64
			if err := effRows.Scan(&em.ID, &cariche, &em.TipoEffetto, &effJSON); err == nil {
				if cariche.Valid {
					n := int(cariche.Int64)
					em.CaricheDaSpendere = &n
				}
				if em.TipoEffetto == "Cura" {
					em.Cura = json.RawMessage(effJSON)
				} else {
					em.EffettoMagico = json.RawMessage(effJSON)
				}
				pm.EffettiMagici = append(pm.EffettiMagici, em)
			}
		}
	}

	o.ProprietaMagiche = &pm
	return nil
}

// ---------------------------------------------------------------------------
// Helper: ordinamento
// ---------------------------------------------------------------------------

// buildOrderClause costruisce la clausola ORDER BY dal parametro sort.
func buildOrderClause(sort string) string {
	allowedFields := map[string]string{
		"nome":         "o.nome",
		"tipo_oggetto": "o.tipo_oggetto",
		"rarita":       "o.rarita",
	}

	direction := "ASC"
	field := sort

	if strings.HasPrefix(sort, "-") {
		direction = "DESC"
		field = sort[1:]
	}

	if col, ok := allowedFields[field]; ok {
		return fmt.Sprintf("ORDER BY %s %s", col, direction)
	}

	return "ORDER BY o.nome ASC"
}
