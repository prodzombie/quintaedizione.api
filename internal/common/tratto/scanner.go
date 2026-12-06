package tratto

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/common/effetti"
)

// ============================================================================
// ScanTratto — helper condiviso per leggere un Tratto dal DB
//
// Usato in tutti i moduli che hanno tabelle con la struttura tratto:
//   - specie_tratti
//   - talenti_benefici
//   - classi_tratti
//   - sottoclassi_tratti
//   - mostri_tratti
//
// La query SQL deve selezionare le colonne in questo ordine:
//   id, nome, descrizione, tipo_azione, tipo_di_sorgente,
//   id_dettaglio_sorgente, innesco, condizione_applicazione, scelte,
//   incantesimi, attacchi, effetti, cure, azioni, risorse, livello,
//   regola_multiclasse, sintesi
// ============================================================================

// TrattoRow contiene i valori raw letti dal DB prima della conversione
type TrattoRow struct {
	ID                     string
	Nome                   string
	Descrizione            sql.NullString
	TipoAzione             sql.NullString
	TipoDiSorgente         sql.NullString
	IDDettaglioSorgente    sql.NullString
	Innesco                sql.NullString
	CondizioneApplicazione sql.NullString
	ScelteJSON             []byte
	IncantesimiJSON        []byte
	AttacchiJSON           []byte
	EffettiJSON            []byte
	CureJSON               []byte
	AzioniJSON             []byte
	RisorseJSON            []byte
	Livello                sql.NullInt64
	RegolaMulticlasse      sql.NullString
	Sintesi                sql.NullString
}

// ScanTrattoRow scansiona una sql.Rows in un TrattoRow
// Usalo nelle query con Rows.Scan
func ScanTrattoRow(rows *sql.Rows) (*TrattoRow, error) {
	r := &TrattoRow{}
	err := rows.Scan(
		&r.ID,
		&r.Nome,
		&r.Descrizione,
		&r.TipoAzione,
		&r.TipoDiSorgente,
		&r.IDDettaglioSorgente,
		&r.Innesco,
		&r.CondizioneApplicazione,
		&r.ScelteJSON,
		&r.IncantesimiJSON,
		&r.AttacchiJSON,
		&r.EffettiJSON,
		&r.CureJSON,
		&r.AzioniJSON,
		&r.RisorseJSON,
		&r.Livello,
		&r.RegolaMulticlasse,
		&r.Sintesi,
	)
	if err != nil {
		return nil, fmt.Errorf("ScanTrattoRow: %w", err)
	}
	return r, nil
}

// ToTratto converte un TrattoRow in un Tratto tipizzato
func (r *TrattoRow) ToTratto() (*Tratto, error) {
	t := &Tratto{
		ID:   r.ID,
		Nome: r.Nome,
	}

	// Campi nullable scalari
	if r.Descrizione.Valid {
		t.Descrizione = &r.Descrizione.String
	}
	if r.Sintesi.Valid && r.Sintesi.String != "" {
		t.Sintesi = &r.Sintesi.String
	}
	if r.TipoAzione.Valid {
		ta := TipoAzione(r.TipoAzione.String)
		t.TipoAzione = &ta
	}
	if r.TipoDiSorgente.Valid {
		ts := TipoSorgente(r.TipoDiSorgente.String)
		t.TipoDiSorgente = &ts
	}
	if r.IDDettaglioSorgente.Valid {
		t.IDDettaglioSorgente = &r.IDDettaglioSorgente.String
	}
	if r.RegolaMulticlasse.Valid {
		t.RegolaMulticlasse = &r.RegolaMulticlasse.String
	}
	if r.Livello.Valid {
		livello := int32(r.Livello.Int64)
		t.Livello = &livello
	}
	if r.Innesco.Valid {
		t.Innesco = &r.Innesco.String
	}
	if r.CondizioneApplicazione.Valid {
		t.CondizioneApplicazione = &r.CondizioneApplicazione.String
	}
	if len(r.ScelteJSON) > 0 && string(r.ScelteJSON) != "null" {
		if err := json.Unmarshal(r.ScelteJSON, &t.Scelte); err != nil {
			return nil, fmt.Errorf("ToTratto scelte: %w", err)
		}
	}

	// Incantesimi
	var inc IncantesimoRefJSONB
	if err := inc.Scan(r.IncantesimiJSON); err != nil {
		return nil, fmt.Errorf("ToTratto incantesimi: %w", err)
	}
	t.Incantesimi = []IncantesimoRef(inc)

	// Attacchi
	var att effetti.AttaccoJSONB
	if err := att.Scan(r.AttacchiJSON); err != nil {
		return nil, fmt.Errorf("ToTratto attacchi: %w", err)
	}
	t.Attacchi = att

	// Effetti
	var eff effetti.EffettoJSONB
	if err := eff.Scan(r.EffettiJSON); err != nil {
		return nil, fmt.Errorf("ToTratto effetti: %w", err)
	}
	t.Effetti = eff

	// Cure
	var cure effetti.CuraJSONB
	if err := cure.Scan(r.CureJSON); err != nil {
		return nil, fmt.Errorf("ToTratto cure: %w", err)
	}
	t.Cure = cure

	// Azioni
	var az AzioneRefJSONB
	if err := az.Scan(r.AzioniJSON); err != nil {
		return nil, fmt.Errorf("ToTratto azioni: %w", err)
	}
	t.Azioni = []AzioneRef(az)

	// Risorse
	var ris RisorseJSONB
	if err := ris.Scan(r.RisorseJSON); err != nil {
		return nil, fmt.Errorf("ToTratto risorse: %w", err)
	}
	t.Risorse = []common.Risorsa(ris)

	return t, nil
}

// ============================================================================
// QUERY HELPER — la SELECT standard per i tratti
// Tutti i moduli devono usare questa costante per garantire
// che l'ordine delle colonne sia sempre coerente con ScanTrattoRow
// ============================================================================

// TrattoSelectColumns è la lista di colonne da selezionare per un Tratto
// Sostituisci {table} con il nome della tabella (es: specie_tratti)
const TrattoSelectColumns = `
	id, nome, descrizione, tipo_azione, tipo_di_sorgente,
	id_dettaglio_sorgente, innesco, condizione_applicazione, scelte,
	incantesimi, attacchi, effetti, cure, azioni, risorse, livello,
	regola_multiclasse, sintesi
`

// Esempio di query in specie:
//
//   query := fmt.Sprintf(`
//       SELECT %s FROM specie_tratti
//       WHERE id_specie = $1 AND id_lignaggio IS NULL
//       ORDER BY id
//   `, tratto.TrattoSelectColumns)
//
//   rows, _ := db.QueryContext(ctx, query, idSpecie)
//   for rows.Next() {
//       row, _ := tratto.ScanTrattoRow(rows)
//       t, _ := row.ToTratto()
//       result = append(result, *t)
//   }
