package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"quintaedizione.api/internal/classi"
	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/common/tratto"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) classi.Repository {
	return &postgresRepository{db: db}
}

// ---------------------------------------------------------------------------
// FindAll
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindAll(ctx context.Context, filtri classi.FiltriClassi) ([]classi.Classe, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if filtri.Nome != nil && *filtri.Nome != "" {
		conditions = append(conditions,
			fmt.Sprintf("LOWER(cl.nome) LIKE LOWER($%d)", argIdx))
		args = append(args, "%"+*filtri.Nome+"%")
		argIdx++
	}

	if filtri.DadoVita != nil && *filtri.DadoVita != "" {
		conditions = append(conditions,
			fmt.Sprintf("cl.dado_vita = $%d", argIdx))
		args = append(args, *filtri.DadoVita)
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
			fmt.Sprintf("cl.doc_riferimento IN (%s)",
				strings.Join(placeholders, ",")))
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	order := "cl.nome ASC"
	if filtri.Sort != nil && *filtri.Sort == "desc" {
		order = "cl.nome DESC"
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM classi cl %s`, where)
	var totale int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("FindAll count: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT cl.id, cl.nome, cl.descrizione,
			cl.doc_riferimento, cl.dado_vita,
			cl.caratteristiche_primarie, cl.competenze,
			cl.caratteristica_incantatore, cl.progressione_incantesimi, cl.multiclasse,
			cl.opzioni_di_classe
		FROM classi cl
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

	var lista []classi.Classe
	for rows.Next() {
		c, err := r.scanClasse(rows)
		if err != nil {
			return nil, 0, err
		}
		if err := r.loadRelazioni(ctx, c); err != nil {
			return nil, 0, err
		}
		lista = append(lista, *c)
	}

	return lista, totale, nil
}

// ---------------------------------------------------------------------------
// FindByID
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindByID(ctx context.Context, id string) (*classi.Classe, error) {
	query := `
		SELECT cl.id, cl.nome, cl.descrizione,
			cl.doc_riferimento, cl.dado_vita,
			cl.caratteristiche_primarie, cl.competenze,
			cl.caratteristica_incantatore, cl.progressione_incantesimi, cl.multiclasse,
			cl.opzioni_di_classe
		FROM classi cl
		WHERE cl.id = $1
	`

	row := r.db.QueryRowContext(ctx, query, id)
	c, err := r.scanClasse(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindByID: %w", err)
	}

	if err := r.loadRelazioni(ctx, c); err != nil {
		return nil, err
	}

	return c, nil
}

// ---------------------------------------------------------------------------
// Helper: scan
// ---------------------------------------------------------------------------

type scanner interface {
	Scan(dest ...interface{}) error
}

func (r *postgresRepository) scanClasse(s scanner) (*classi.Classe, error) {
	var c classi.Classe
	var descrizione sql.NullString
	var caratPrimarieJSON, competenzeJSON, multiclasseJSON, opzioniJSON []byte
	var caratteristicaIncantatore, progressione sql.NullString

	err := s.Scan(
		&c.ID,
		&c.Nome,
		&descrizione,
		&c.DocumentazioneRiferimento,
		&c.DadoVita,
		&caratPrimarieJSON,
		&competenzeJSON,
		&caratteristicaIncantatore,
		&progressione,
		&multiclasseJSON,
		&opzioniJSON,
	)
	if err != nil {
		return nil, err
	}
	if opzioniJSON != nil {
		if err := json.Unmarshal(opzioniJSON, &c.OpzioniDiClasse); err != nil {
			return nil, fmt.Errorf("scanClasse opzioni_di_classe: %w", err)
		}
	}
	if caratteristicaIncantatore.Valid {
		c.CaratteristicaIncantatore = &caratteristicaIncantatore.String
	}
	if progressione.Valid {
		c.ProgressioneIncantesimi = &progressione.String
	}
	if multiclasseJSON != nil {
		var m classi.MulticlasseClasse
		if err := json.Unmarshal(multiclasseJSON, &m); err != nil {
			return nil, fmt.Errorf("scanClasse multiclasse: %w", err)
		}
		c.Multiclasse = &m
	}

	if caratPrimarieJSON != nil {
		var cp classi.CaratteristichePrimarie
		if err := json.Unmarshal(caratPrimarieJSON, &cp); err != nil {
			return nil, fmt.Errorf("scanClasse caratteristiche_primarie: %w", err)
		}
		c.CaratteristichePrimarie = &cp
	}
	if competenzeJSON != nil {
		var comp classi.CompetenzeClasse
		if err := json.Unmarshal(competenzeJSON, &comp); err != nil {
			return nil, fmt.Errorf("scanClasse competenze: %w", err)
		}
		c.Competenze = &comp
	}

	if descrizione.Valid {
		c.Descrizione = &descrizione.String
	}

	return &c, nil
}

// ---------------------------------------------------------------------------
// Helper: carica tutte le relazioni
// ---------------------------------------------------------------------------

func (r *postgresRepository) loadRelazioni(ctx context.Context, c *classi.Classe) error {
	var err error

	// Sottoclassi
	c.ElencoSottoclassi, err = r.loadSottoclassi(ctx, c.ID)
	if err != nil {
		return err
	}

	// Equipaggiamento di partenza (opzioni A/B/C)
	opzioni, err := r.loadEquipaggiamentoOpzioni(ctx, c.ID)
	if err != nil {
		return err
	}
	if len(opzioni) > 0 {
		c.EquipaggiamentoDiPartenza = &common.EquipaggiamentoDiPartenza{
			OpzioneA: opzioni["A"],
			OpzioneB: opzioni["B"],
			OpzioneC: opzioni["C"],
		}
	}

	// Proprietà per livello
	c.ProprietaDiClasse, err = r.loadProprietaLivelli(ctx, c.ID)
	if err != nil {
		return err
	}

	return nil
}

func (r *postgresRepository) loadSottoclassi(ctx context.Context, id string) ([]classi.SottoclasseRef, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id_sottoclasse FROM classi_sottoclassi
		 WHERE id_classe = $1 ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("loadSottoclassi: %w", err)
	}
	defer rows.Close()

	var result []classi.SottoclasseRef
	for rows.Next() {
		var s classi.SottoclasseRef
		if err := rows.Scan(&s.IDSottoclasse); err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("loadSottoclassi: %w", err)
	}

	if result == nil {
		result = []classi.SottoclasseRef{}
	}
	return result, nil
}

// loadEquipaggiamentoOpzioni legge le righe delle opzioni A/B/C: una riga con
// l'oggetto va tra gli oggetti, una senza (il borsellino) tra le monete.
func (r *postgresRepository) loadEquipaggiamentoOpzioni(ctx context.Context, id string) (map[string]*common.OpzioneEquipaggiamento, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT opzione, id_oggetto, quantita, borsellino
		 FROM classi_equipaggiamento_opzioni
		 WHERE id_classe = $1 ORDER BY opzione, id`, id)
	if err != nil {
		return nil, fmt.Errorf("loadEquipaggiamentoOpzioni: %w", err)
	}
	defer rows.Close()

	result := map[string]*common.OpzioneEquipaggiamento{}
	for rows.Next() {
		var opzione string
		var quantita int
		var idOggetto sql.NullString
		var borsellinoJSON []byte

		if err := rows.Scan(&opzione, &idOggetto, &quantita, &borsellinoJSON); err != nil {
			return nil, err
		}
		o := result[opzione]
		if o == nil {
			o = &common.OpzioneEquipaggiamento{Oggetti: []common.OggettoEquipaggiamento{}, Borsellino: []common.Importo{}}
			result[opzione] = o
		}
		if idOggetto.Valid {
			o.Oggetti = append(o.Oggetti, common.OggettoEquipaggiamento{IDOggetto: idOggetto.String, Quantita: quantita})
		}
		if borsellinoJSON != nil {
			var importi []common.Importo
			if err := json.Unmarshal(borsellinoJSON, &importi); err != nil {
				return nil, fmt.Errorf("loadEquipaggiamentoOpzioni: borsellino: %w", err)
			}
			o.Borsellino = append(o.Borsellino, importi...)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("loadEquipaggiamentoOpzioni: %w", err)
	}

	return result, nil
}

func (r *postgresRepository) loadProprietaLivelli(ctx context.Context, id string) ([]classi.ProprietaLivello, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, livello_classe, bonus_competenza, incantesimi_di_classe, modificatori_velocita
		 FROM classi_proprieta
		 WHERE id_classe = $1
		 ORDER BY livello_classe ASC`, id)
	if err != nil {
		return nil, fmt.Errorf("loadProprietaLivelli: %w", err)
	}
	defer rows.Close()

	var result []classi.ProprietaLivello
	for rows.Next() {
		var pl classi.ProprietaLivello
		var propID string
		var incantesimiJSON []byte
		var modVelocitaJSON []byte

		var bonusCompetenza int
		if err := rows.Scan(&propID, &pl.LivelloClasse, &bonusCompetenza, &incantesimiJSON, &modVelocitaJSON); err != nil {
			return nil, err
		}
		pl.BonusCompetenza = &bonusCompetenza

		if incantesimiJSON != nil {
			var ic classi.IncantesimiClasse
			if err := json.Unmarshal(incantesimiJSON, &ic); err != nil {
				return nil, fmt.Errorf("loadProprietaLivelli incantesimi: %w", err)
			}
			pl.IncantesimiDiClasse = &ic
		}
		if modVelocitaJSON != nil {
			if err := json.Unmarshal(modVelocitaJSON, &pl.ModificatoriVelocita); err != nil {
				return nil, fmt.Errorf("loadProprietaLivelli modificatori_velocita: %w", err)
			}
		}

		// Tratti per questo livello
		pl.TrattoDiClasse, err = r.loadTratti(ctx, id, propID)
		if err != nil {
			return nil, err
		}

		// Risorse e valori della tabella per questo livello
		pl.RisorseDiClasse, err = r.loadRisorsa(ctx, id, propID)
		if err != nil {
			return nil, err
		}
		pl.ValoriDiClasse, err = r.loadValori(ctx, id, propID)
		if err != nil {
			return nil, err
		}

		result = append(result, pl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("loadProprietaLivelli: %w", err)
	}

	if result == nil {
		result = []classi.ProprietaLivello{}
	}
	return result, nil
}

func (r *postgresRepository) loadTratti(ctx context.Context, idClasse string, propID string) ([]tratto.Tratto, error) {
	query := fmt.Sprintf(`
        SELECT %s FROM tratti
        WHERE owner_type = 'Classe' AND owner_id = $1 AND id_proprieta = $2
        ORDER BY id
    `, tratto.TrattoSelectColumns)

	rows, err := r.db.QueryContext(ctx, query, idClasse, propID)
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

// ---------------------------------------------------------------------------
// FindSottoclassiByClasse
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindSottoclassiByClasse(ctx context.Context, idClasse string, filtri classi.FiltriSottoclassi) ([]classi.SottoClasse, int, error) {
	conditions := []string{"sc.id_classe = $1"}
	args := []interface{}{idClasse}
	argIdx := 2

	if filtri.Nome != nil && *filtri.Nome != "" {
		conditions = append(conditions,
			fmt.Sprintf("LOWER(sc.nome) LIKE LOWER($%d)", argIdx))
		args = append(args, "%"+*filtri.Nome+"%")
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
			fmt.Sprintf("sc.doc_riferimento IN (%s)",
				strings.Join(placeholders, ",")))
	}

	where := "WHERE " + strings.Join(conditions, " AND ")

	order := "sc.nome ASC"
	if filtri.Sort != nil && *filtri.Sort == "desc" {
		order = "sc.nome DESC"
	}

	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM sottoclassi sc %s`, where)
	var totale int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("FindSottoclassiByClasse count: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT sc.id, sc.nome, sc.descrizione, sc.doc_riferimento, sc.id_classe
		FROM sottoclassi sc
		%s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, where, order, argIdx, argIdx+1)

	args = append(args, filtri.Limit, filtri.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("FindSottoclassiByClasse query: %w", err)
	}
	defer rows.Close()

	var lista []classi.SottoClasse
	for rows.Next() {
		sc, err := r.scanSottoclasse(rows)
		if err != nil {
			return nil, 0, err
		}
		if err := r.loadProprietaSottoclasse(ctx, sc); err != nil {
			return nil, 0, err
		}
		lista = append(lista, *sc)
	}

	if lista == nil {
		lista = []classi.SottoClasse{}
	}

	return lista, totale, nil
}

// ---------------------------------------------------------------------------
// FindSottoclasseByID
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindSottoclasseByID(ctx context.Context, idClasse string, idSottoclasse string) (*classi.SottoClasse, error) {
	query := `
		SELECT sc.id, sc.nome, sc.descrizione, sc.doc_riferimento, sc.id_classe
		FROM sottoclassi sc
		WHERE sc.id_classe = $1 AND sc.id = $2
	`

	row := r.db.QueryRowContext(ctx, query, idClasse, idSottoclasse)
	sc, err := r.scanSottoclasse(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindSottoclasseByID: %w", err)
	}

	if err := r.loadProprietaSottoclasse(ctx, sc); err != nil {
		return nil, err
	}

	return sc, nil
}

// ---------------------------------------------------------------------------
// FindSottoclassiByID
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindSottoclassiByID(ctx context.Context, idSottoclasse string) (*classi.SottoClasse, error) {
	query := `
		SELECT sc.id, sc.nome, sc.descrizione, sc.doc_riferimento, sc.id_classe
		FROM sottoclassi sc
		WHERE sc.id = $1 
	`

	row := r.db.QueryRowContext(ctx, query, idSottoclasse)
	sc, err := r.scanSottoclasse(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindSottoclassiByID: %w", err)
	}

	if err := r.loadProprietaSottoclasse(ctx, sc); err != nil {
		return nil, err
	}

	return sc, nil
}

// ---------------------------------------------------------------------------
// Helper: scan sottoclasse
// ---------------------------------------------------------------------------

func (r *postgresRepository) scanSottoclasse(s scanner) (*classi.SottoClasse, error) {
	var sc classi.SottoClasse
	var descrizione sql.NullString

	err := s.Scan(
		&sc.ID,
		&sc.Nome,
		&descrizione,
		&sc.DocumentazioneRiferimento,
		&sc.IDClasseAssociata,
	)
	if err != nil {
		return nil, err
	}

	if descrizione.Valid {
		sc.Descrizione = &descrizione.String
	}

	return &sc, nil
}

// ---------------------------------------------------------------------------
// Helper: carica proprietà sottoclasse
// ---------------------------------------------------------------------------

func (r *postgresRepository) loadProprietaSottoclasse(ctx context.Context, sc *classi.SottoClasse) error {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, livello_classe, bonus_competenza, incantesimi_di_classe, modificatori_velocita
		 FROM sottoclassi_proprieta
		 WHERE id_sottoclasse = $1
		 ORDER BY livello_classe ASC`, sc.ID)
	if err != nil {
		return fmt.Errorf("loadProprietaSottoclasse: %w", err)
	}
	defer rows.Close()

	var result []classi.ProprietaLivello
	for rows.Next() {
		var pl classi.ProprietaLivello
		var propID string
		var bonusCompetenza sql.NullInt32
		var incantesimiJSON []byte
		var modVelocitaJSON []byte

		if err := rows.Scan(&propID, &pl.LivelloClasse, &bonusCompetenza, &incantesimiJSON, &modVelocitaJSON); err != nil {
			return err
		}
		// bonus_competenza è sempre NULL per le sottoclassi: il valore è
		// quello del livello della classe padre, la sottoclasse non ne ha
		// uno proprio e la risposta non lo riporta
		if bonusCompetenza.Valid {
			valore := int(bonusCompetenza.Int32)
			pl.BonusCompetenza = &valore
		}

		if incantesimiJSON != nil {
			var ic classi.IncantesimiClasse
			if err := json.Unmarshal(incantesimiJSON, &ic); err != nil {
				return fmt.Errorf("loadProprietaSottoclasse incantesimi: %w", err)
			}
			pl.IncantesimiDiClasse = &ic
		}
		if modVelocitaJSON != nil {
			if err := json.Unmarshal(modVelocitaJSON, &pl.ModificatoriVelocita); err != nil {
				return fmt.Errorf("loadProprietaSottoclasse modificatori_velocita: %w", err)
			}
		}

		// Tratti per questo livello
		pl.TrattoDiClasse, err = r.loadTrattiSottoclasse(ctx, sc.ID, propID)
		if err != nil {
			return err
		}

		// Risorsa per questo livello
		pl.RisorseDiClasse, err = r.loadRisorsaSottoclasse(ctx, sc.ID, propID)
		if err != nil {
			return err
		}

		// Incantesimi di dominio/patrono/giuramento per questo livello
		pl.IncantesimiDiSottoclasse, err = r.loadIncantesimiSottoclasse(ctx, sc.ID, propID)
		if err != nil {
			return err
		}

		result = append(result, pl)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("loadProprietaSottoclasse: %w", err)
	}

	if result == nil {
		result = []classi.ProprietaLivello{}
	}

	sc.ProprietaDiSottoclasse = result
	return nil
}

func (r *postgresRepository) loadTrattiSottoclasse(ctx context.Context, idClasse string, propID string) ([]tratto.Tratto, error) {
	query := fmt.Sprintf(`
        SELECT %s FROM tratti
        WHERE owner_type = 'Sottoclasse' AND owner_id = $1 AND id_proprieta = $2
        ORDER BY id
    `, tratto.TrattoSelectColumns)

	rows, err := r.db.QueryContext(ctx, query, idClasse, propID)
	if err != nil {
		return nil, fmt.Errorf("loadTrattiSottoclasse: %w", err)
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

// loadRisorsa carica le risorse da spendere di un livello; le righe di
// classi_risorse segnate valore_di_classe sono i valori della tabella e le
// carica loadValori (esito 78).
func (r *postgresRepository) loadRisorsa(ctx context.Context, idClasse string, propID string) ([]common.Risorsa, error) {
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
        SELECT %s FROM classi_risorse
        WHERE id_classe = $1 AND id_proprieta = $2 AND NOT valore_di_classe
        ORDER BY id
    `, common.RisorsaSelectColumns), idClasse, propID)
	if err != nil {
		return nil, fmt.Errorf("loadRisorsa: %w", err)
	}
	defer rows.Close()

	var result []common.Risorsa
	for rows.Next() {
		res, err := common.ScanRisorsa(rows)
		if err != nil {
			return nil, fmt.Errorf("loadRisorsa: %w", err)
		}
		result = append(result, *res)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("loadRisorsa: %w", err)
	}
	return result, nil
}

// loadValori carica i valori della tabella di un livello (Danni dell'Ira,
// Dado di Arti Marziali): le righe di classi_risorse segnate valore_di_classe,
// con l'intero in valore_massimo oppure il dado in numero_dadi e tipo_dado.
func (r *postgresRepository) loadValori(ctx context.Context, idClasse string, propID string) ([]classi.ValoreDiClasse, error) {
	rows, err := r.db.QueryContext(ctx, `
        SELECT id, nome, valore_massimo, numero_dadi, tipo_dado FROM classi_risorse
        WHERE id_classe = $1 AND id_proprieta = $2 AND valore_di_classe
        ORDER BY id
    `, idClasse, propID)
	if err != nil {
		return nil, fmt.Errorf("loadValori: %w", err)
	}
	defer rows.Close()

	var result []classi.ValoreDiClasse
	for rows.Next() {
		var v classi.ValoreDiClasse
		var valore, numeroDadi sql.NullInt32
		var tipoDado sql.NullString
		if err := rows.Scan(&v.ID, &v.Nome, &valore, &numeroDadi, &tipoDado); err != nil {
			return nil, fmt.Errorf("loadValori: %w", err)
		}
		if tipoDado.Valid && tipoDado.String != "" {
			d := common.TipoDado(tipoDado.String)
			v.TipoDado = &d
			n := int32(1)
			if numeroDadi.Valid {
				n = numeroDadi.Int32
			}
			v.NumeroDadi = &n
		} else if valore.Valid {
			n := valore.Int32
			v.Valore = &n
		}
		result = append(result, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("loadValori: %w", err)
	}
	return result, nil
}

// loadIncantesimiSottoclasse carica gli incantesimi di dominio/patrono/
// giuramento concessi da un privilegio di sottoclasse (sottoclassi_incantesimi).
func (r *postgresRepository) loadIncantesimiSottoclasse(ctx context.Context, idSottoClasse string, propID string) ([]classi.IncantesimoRef, error) {
	rows, err := r.db.QueryContext(ctx, `
        SELECT id_incantesimo, livello FROM sottoclassi_incantesimi
        WHERE id_sottoclasse = $1 AND id_proprieta = $2
        ORDER BY livello ASC, id_incantesimo ASC
    `, idSottoClasse, propID)
	if err != nil {
		return nil, fmt.Errorf("loadIncantesimiSottoclasse: %w", err)
	}
	defer rows.Close()

	var result []classi.IncantesimoRef
	for rows.Next() {
		var ref classi.IncantesimoRef
		var livello sql.NullInt32
		if err := rows.Scan(&ref.IDIncantesimo, &livello); err != nil {
			return nil, err
		}
		if livello.Valid && livello.Int32 > 0 {
			l := livello.Int32
			ref.DalLivello = &l
		}
		result = append(result, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("loadIncantesimiSottoclasse: %w", err)
	}
	return result, nil
}

func (r *postgresRepository) loadRisorsaSottoclasse(ctx context.Context, idSottoClasse string, propID string) ([]common.Risorsa, error) {
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
        SELECT %s FROM sottoclassi_risorse
        WHERE id_sottoclasse = $1 AND id_proprieta = $2
        ORDER BY id
    `, common.RisorsaSelectColumns), idSottoClasse, propID)
	if err != nil {
		return nil, fmt.Errorf("loadRisorsaSottoclasse: %w", err)
	}
	defer rows.Close()

	var result []common.Risorsa
	for rows.Next() {
		res, err := common.ScanRisorsa(rows)
		if err != nil {
			return nil, fmt.Errorf("loadRisorsaSottoclasse: %w", err)
		}
		result = append(result, *res)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("loadRisorsaSottoclasse: %w", err)
	}
	return result, nil
}
