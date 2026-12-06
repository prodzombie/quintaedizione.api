package common

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

// RisorsaSelectColumns sono le colonne di una Risorsa, uguali in
// mostri_risorse, classi_risorse e sottoclassi_risorse; l'ordine è quello
// atteso da ScanRisorsa.
const RisorsaSelectColumns = `
	id, nome, valore_attuale, valore_massimo, numero_dadi, tipo_dado,
	reset_con_riposo_breve, reset_con_riposo_lungo, reset_alba, reset_inizio_turno,
	proprieta_recupero, proprieta_recupero_riposo_breve,
	formula_valore_massimo, ricarica, valore_massimo_situazionale
`

// ScanRisorsa legge una riga selezionata con RisorsaSelectColumns.
func ScanRisorsa(rows *sql.Rows) (*Risorsa, error) {
	var res Risorsa
	var numeroDadi sql.NullInt32
	var tipoDado sql.NullString
	var resetBreve, resetLungo, resetAlba, resetTurno sql.NullBool
	var propJSON, propBreveJSON, formulaJSON, ricaricaJSON, situazionaleJSON []byte

	if err := rows.Scan(
		&res.ID, &res.Nome, &res.ValoreAttuale, &res.ValoreMassimo,
		&numeroDadi, &tipoDado,
		&resetBreve, &resetLungo, &resetAlba, &resetTurno,
		&propJSON, &propBreveJSON, &formulaJSON, &ricaricaJSON, &situazionaleJSON,
	); err != nil {
		return nil, err
	}

	if numeroDadi.Valid {
		res.NumeroDadi = &numeroDadi.Int32
	}
	if tipoDado.Valid {
		td := TipoDado(tipoDado.String)
		res.TipoDado = &td
	}
	res.ResetConRiposoBreve = resetBreve.Bool
	res.ResetConRiposoLungo = resetLungo.Bool
	res.ResetAlba = resetAlba.Bool
	res.ResetInizioTurno = resetTurno.Bool

	campi := []struct {
		nome string
		dati []byte
		dest interface{}
	}{
		{"proprieta_recupero", propJSON, &res.ProprietaRecupero},
		{"proprieta_recupero_riposo_breve", propBreveJSON, &res.ProprietaRecuperoRiposoBreve},
		{"formula_valore_massimo", formulaJSON, &res.FormulaValoreMassimo},
		{"ricarica", ricaricaJSON, &res.Ricarica},
		{"valore_massimo_situazionale", situazionaleJSON, &res.ValoreMassimoSituazionale},
	}
	for _, c := range campi {
		if c.dati == nil {
			continue
		}
		if err := json.Unmarshal(c.dati, c.dest); err != nil {
			return nil, fmt.Errorf("%s: %w", c.nome, err)
		}
	}
	return &res, nil
}
