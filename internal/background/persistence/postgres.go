package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"quintaedizione.api/internal/background"
	"quintaedizione.api/internal/common"
)

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) background.Repository {
	return &postgresRepository{db: db}
}

// ---------------------------------------------------------------------------
// FindAll
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindAll(ctx context.Context, filtri background.FiltriBG) ([]background.Background, int, error) {
	// Costruisci la WHERE clause dinamicamente
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if filtri.Nome != nil && *filtri.Nome != "" {
		conditions = append(conditions, fmt.Sprintf("LOWER(b.nome) LIKE LOWER($%d)", argIdx))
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
			fmt.Sprintf("b.doc_riferimento IN (%s)", strings.Join(placeholders, ",")))
	}

	if len(filtri.CaratteristicheAssociate) > 0 {
		placeholders := []string{}
		for _, car := range filtri.CaratteristicheAssociate {
			placeholders = append(placeholders, fmt.Sprintf("$%d", argIdx))
			args = append(args, car)
			argIdx++
		}
		conditions = append(conditions, fmt.Sprintf(
			"EXISTS (SELECT 1 FROM background_caratteristiche bc WHERE bc.id_background = b.id AND bc.caratteristica IN (%s))",
			strings.Join(placeholders, ",")))
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Ordine
	order := "b.nome ASC"
	if filtri.Sort != nil && *filtri.Sort == "desc" {
		order = "b.nome DESC"
	}

	// Count totale
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM background b %s`, where)
	var totale int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totale); err != nil {
		return nil, 0, fmt.Errorf("FindAll count: %w", err)
	}

	// Query principale
	query := fmt.Sprintf(`
        SELECT 
            b.id,
            b.nome,
            b.doc_riferimento,
            b.id_talento,
            b.equipaggiamento_opzione_b
        FROM background b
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

	var lista []background.Background
	for rows.Next() {
		bg, err := r.scanBackground(rows)
		if err != nil {
			return nil, 0, err
		}

		// Carica relazioni
		if err := r.loadRelazioni(ctx, bg); err != nil {
			return nil, 0, err
		}

		lista = append(lista, *bg)
	}

	return lista, totale, nil
}

// ---------------------------------------------------------------------------
// FindByID
// ---------------------------------------------------------------------------

func (r *postgresRepository) FindByID(ctx context.Context, id string) (*background.Background, error) {
	query := `
        SELECT 
            b.id,
            b.nome,
            b.doc_riferimento,
            b.id_talento,
            b.equipaggiamento_opzione_b
        FROM background b
        WHERE b.id = $1
    `

	row := r.db.QueryRowContext(ctx, query, id)
	bg, err := r.scanBackground(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindByID: %w", err)
	}

	if err := r.loadRelazioni(ctx, bg); err != nil {
		return nil, err
	}

	return bg, nil
}

// ---------------------------------------------------------------------------
// Helper: scan
// ---------------------------------------------------------------------------

type scanner interface {
	Scan(dest ...interface{}) error
}

func (r *postgresRepository) scanBackground(s scanner) (*background.Background, error) {
	var bg background.Background
	var idTalento sql.NullString
	var opzioneBJSON []byte

	err := s.Scan(
		&bg.ID,
		&bg.Nome,
		&bg.DocumentazioneRiferimento,
		&idTalento,
		&opzioneBJSON,
	)
	if err != nil {
		return nil, err
	}

	if idTalento.Valid {
		bg.IDTalento = &idTalento.String
	}

	// opzione-b: nel database un importo, nell'API un'opzione di sole monete
	if opzioneBJSON != nil {
		bg.Equipaggiamento = &common.EquipaggiamentoDiPartenza{}
		var opB common.Importo
		if err := json.Unmarshal(opzioneBJSON, &opB); err != nil {
			return nil, fmt.Errorf("scanBackground opzione-b: %w", err)
		}
		bg.Equipaggiamento.OpzioneB = &common.OpzioneEquipaggiamento{Oggetti: []common.OggettoEquipaggiamento{}, Borsellino: []common.Importo{opB}}
	}

	return &bg, nil
}

// ---------------------------------------------------------------------------
// Helper: carica relazioni
// ---------------------------------------------------------------------------

func (r *postgresRepository) loadRelazioni(ctx context.Context, bg *background.Background) error {
	var err error

	// Caratteristiche associate
	bg.CaratteristicheAssociate, err = r.loadCaratteristiche(ctx, bg.ID)
	if err != nil {
		return err
	}

	// Competenze abilità
	bg.CompetenzaAbilita, err = r.loadCompetenzaAbilita(ctx, bg.ID)
	if err != nil {
		return err
	}

	// Competenze utensili
	bg.CompetenzaUtensili, err = r.loadCompetenzaUtensili(ctx, bg.ID)
	if err != nil {
		return err
	}

	// Equipaggiamento opzione-a
	oggetti, borsellino, err := r.loadEquipaggiamentoOpzioneA(ctx, bg.ID)
	if err != nil {
		return err
	}
	if len(oggetti) > 0 || len(borsellino) > 0 {
		if bg.Equipaggiamento == nil {
			bg.Equipaggiamento = &common.EquipaggiamentoDiPartenza{}
		}
		if oggetti == nil {
			oggetti = []common.OggettoEquipaggiamento{}
		}
		if borsellino == nil {
			borsellino = []common.Importo{}
		}
		bg.Equipaggiamento.OpzioneA = &common.OpzioneEquipaggiamento{
			Oggetti:    oggetti,
			Borsellino: borsellino,
		}
	}

	return nil
}

func (r *postgresRepository) loadCaratteristiche(ctx context.Context, id string) ([]common.Caratteristica, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT caratteristica FROM background_caratteristiche WHERE id_background = $1 ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("loadCaratteristiche: %w", err)
	}
	defer rows.Close()

	var result []common.Caratteristica
	for rows.Next() {
		var c common.Caratteristica
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}

		if !c.Valid() {
			return nil, fmt.Errorf("loadCaratteristiche: Caratteristica non Valida %v", c)
		}

		result = append(result, c)

	}

	return result, nil

}

func (r *postgresRepository) loadCompetenzaAbilita(ctx context.Context, id string) ([]common.AbilitaStruct, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT abilita, competenza, expertise, bonus, caratteristiche_collegate
        FROM background_competenze_abilita
        WHERE id_background = $1
        ORDER BY id
    `, id)
	if err != nil {
		return nil, fmt.Errorf("loadCompetenzaAbilita: %w", err)
	}
	defer rows.Close()

	var result []common.AbilitaStruct

	for rows.Next() {
		var abilitaStr string
		var bonus sql.NullInt32
		var car sql.NullString

		aStruct := common.AbilitaStruct{}

		if err := rows.Scan(
			&abilitaStr,
			&aStruct.Competenza,
			&aStruct.Expertise,
			&bonus,
			&car,
		); err != nil {
			return nil, fmt.Errorf("loadCompetenzaAbilita scan: %w", err)
		}

		// Valida e assegna Abilita
		a := common.Abilita(abilitaStr)
		if !a.Valid() {
			return nil, fmt.Errorf("loadCompetenzaAbilita: abilità non valida: %s", abilitaStr)
		}
		aStruct.AbilitaID = a

		// Bonus nullable
		if bonus.Valid {
			v := bonus.Int32
			aStruct.Bonus = &v
		}

		// Caratteristica collegata: nullable, non ancora popolata da
		// nessuna pipeline di seed — valida solo se presente.
		if car.Valid {
			cr := common.Caratteristica(car.String)
			if !cr.Valid() {
				return nil, fmt.Errorf("loadCompetenzaAbilita: caratteristica non valida: %s", car.String)
			}
			aStruct.CaratteristicaCollegata = &cr
		}

		result = append(result, aStruct)
	}

	if result == nil {
		result = []common.AbilitaStruct{}
	}

	return result, nil
}

func (r *postgresRepository) loadCompetenzaUtensili(ctx context.Context, id string) ([]background.CompetenzaUtensile, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id_utensile FROM background_competenze_utensili WHERE id_background = $1 ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("loadCompetenzaUtensili: %w", err)
	}
	defer rows.Close()

	var result []background.CompetenzaUtensile
	for rows.Next() {
		var cu background.CompetenzaUtensile
		if err := rows.Scan(&cu.IDUtensile); err != nil {
			return nil, err
		}
		result = append(result, cu)
	}
	// lista vuota e non null: lo swagger dichiara un array non nullable
	if result == nil {
		result = []background.CompetenzaUtensile{}
	}
	return result, nil
}

func (r *postgresRepository) loadEquipaggiamentoOpzioneA(ctx context.Context, id string) ([]common.OggettoEquipaggiamento, []common.Importo, error) {
	rows, err := r.db.QueryContext(ctx, `
        SELECT id_oggetto, quantita, borsellino 
        FROM background_equipaggiamento_opzione_a 
        WHERE id_background = $1 
        ORDER BY id`, id)
	if err != nil {
		return nil, nil, fmt.Errorf("loadEquipaggiamentoOpzioneA: %w", err)
	}
	defer rows.Close()

	var oggetti []common.OggettoEquipaggiamento
	var borsellino []common.Importo

	for rows.Next() {
		var idOggetto sql.NullString
		var quantita int
		var borsellinoJSON []byte

		if err := rows.Scan(&idOggetto, &quantita, &borsellinoJSON); err != nil {
			return nil, nil, err
		}

		// Riga borsellino (id_oggetto NULL)
		if !idOggetto.Valid {
			if borsellinoJSON != nil {
				if err := json.Unmarshal(borsellinoJSON, &borsellino); err != nil {
					return nil, nil, fmt.Errorf("unmarshal borsellino: %w", err)
				}
			}
			continue
		}

		// Riga oggetto normale
		oggetti = append(oggetti, common.OggettoEquipaggiamento{
			IDOggetto: idOggetto.String,
			Quantita:  quantita,
		})
	}

	return oggetti, borsellino, nil
}
