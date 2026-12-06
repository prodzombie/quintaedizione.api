package mostri

import (
	"encoding/json"
	"fmt"

	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/common/effetti"
	"quintaedizione.api/internal/common/tratto"
	"quintaedizione.api/internal/incantesimi"
)

// Mostro rappresenta lo schema Mostro dello swagger
type Mostro struct {
	ID                        string        `json:"id"`
	Nome                      string        `json:"nome"`
	Descrizione               *string       `json:"descrizione,omitempty"`
	DocumentazioneRiferimento string        `json:"documentazione-di-riferimento"`
	Taglia                    common.Taglia `json:"taglia"`
	// DettaglioTaglia: la riga della taglia della scheda quando dice più
	// della taglia di riferimento ("Medio o Piccolo")
	DettaglioTaglia *string              `json:"dettaglio-taglia,omitempty"`
	Allineamento    *common.Allineamento `json:"allineamento,omitempty"`
	TipoCreatura    common.TipoCreatura  `json:"tipo-creatura"`
	SottoTipo       *string              `json:"sotto-tipo,omitempty"`
	ClasseArmatura  int                  `json:"classe-armatura"`
	// ClasseArmaturaFormula: testo della CA quando dipende da altro
	// ("14 + il livello dell'incantesimo")
	ClasseArmaturaFormula  *string `json:"classe-armatura-formula,omitempty"`
	ModificatoreIniziativa int     `json:"modificatore-iniziativa"`
	// decimale: 1/8, 1/4, 1/2 sono 0.125, 0.25, 0.5
	// GradoSfida: nil per le creature senza grado sfida (schede delle
	// creature evocate), diverso dal grado sfida 0
	GradoSfida         *float64             `json:"grado-sfida"`
	PuntiFerita        *int                 `json:"punti-ferita,omitempty"`
	PuntiFeritaFormula *string              `json:"punti-ferita-formula,omitempty"`
	DadiPuntiFerita    *DadiPuntiFerita     `json:"dadi-punti-ferita,omitempty"`
	BonusCompetenza    int                  `json:"bonus-competenza"`
	Velocità           []common.Velocita    `json:"velocità"`
	Caratteristiche    []Caratteristica     `json:"caratteristiche"`
	Abilità            []Abilita            `json:"abilità"`
	Resistenze         []DifesaRef          `json:"resistenze"`
	Immunità           []DifesaRef          `json:"immunità"`
	Vulnerabilità      []DifesaRef          `json:"vulnerabilità"`
	Sensi              []Senso              `json:"sensi"`
	Linguaggi          *[]LinguaRef         `json:"linguaggi"`
	PuntiEsperienza    []PuntiEsperienza    `json:"punti-esperienza"`
	Tratti             []tratto.Tratto      `json:"tratti"`
	Attacchi           []effetti.Attacco    `json:"attacchi"`
	Azioni             []Azione             `json:"azioni"`
	Risorse            []common.Risorsa     `json:"risorse"`
	Equipaggiamento    []RiferimentoOggetto `json:"equipaggiamento,omitempty"`
	Incantesimi        []IncantesimoMostro  `json:"incantesimi,omitempty"`
	AzioniLeggendarie  *AzioniLeggendarie   `json:"azioni-leggendarie,omitempty"`
	// Kaiju: solo per i mostri con il sottotipo Kaiju (vedi kaiju.go)
	Kaiju *Kaiju `json:"kaiju,omitempty"`
	// Fasi: le fasi dopo la prima (vedi fasi.go); nel catalogo non ce ne sono
	Fasi []FaseMostro `json:"fasi,omitempty"`
	// Habitat: dove vive (schema RiferimentoHabitat); l'SRD non lo dà, i
	// mostri del catalogo non ne hanno
	Habitat []RiferimentoHabitat `json:"habitat,omitempty"`
}

// RiferimentoHabitat: un habitat del catalogo (GET /habitat) o di un utente.
type RiferimentoHabitat struct {
	IDHabitat string  `json:"id-habitat"`
	Nome      *string `json:"nome,omitempty"`
}

// IncantesimoMostro è un incantesimo dello statblock (schema
// IncantesimoMostro): riferimento al catalogo con frequenza e parametri di
// lancio del mostro.
type IncantesimoMostro struct {
	IDIncantesimo    *string                `json:"id-incantesimo,omitempty"`
	Nome             string                 `json:"nome"`
	Frequenza        *string                `json:"frequenza,omitempty"`
	VolteAlGiorno    *int                   `json:"volte-al-giorno,omitempty"`
	LivelloLancio    *int                   `json:"livello-lancio,omitempty"`
	Nota             *string                `json:"nota,omitempty"`
	Caratteristica   *common.Caratteristica `json:"caratteristica,omitempty"`
	ClasseDifficolta *int                   `json:"classe-difficoltà,omitempty"`
	BonusAttacco     *int                   `json:"bonus-attacco,omitempty"`
	Fonte            *string                `json:"fonte,omitempty"`
	IDFonte          *string                `json:"id-fonte,omitempty"`
}

// RiferimentoOggetto è una voce dell'equipaggiamento dello statblock
// (schema RiferimentoOggettoMostro): IDOggetto è nullo se il nome non
// corrisponde a nessuna voce del catalogo.
type RiferimentoOggetto struct {
	IDOggetto *string `json:"id-oggetto,omitempty"`
	Nome      string  `json:"nome"`
	Quantita  int     `json:"quantità"`
}

// Caratteristica rappresenta il valore di una caratteristica del mostro
type Caratteristica struct {
	Caratteristica common.Caratteristica `json:"caratteristica"`
	Valore         int                   `json:"valore"`
	Modificatore   int                   `json:"modificatore"`
	TiroSalvezza   *int                  `json:"tiro-salvezza,omitempty"`
}

// Abilita rappresenta un'abilità del mostro con il suo modificatore
type Abilita struct {
	Abilita      common.Abilita `json:"abilità"`
	Modificatore int            `json:"modificatore"`
}

type DifesaRef struct {
	Categoria      common.CategoriaDannoCondizione `json:"categoria"` // ← da common
	TipoDanno      *common.ElencoTipoDanno         `json:"tipo-di-danno,omitempty"`
	TipoCondizione *common.ElencoCondizioni        `json:"tipo-di-condizione,omitempty"`
}

// Senso rappresenta lo schema Senso dello swagger
type Senso struct {
	Nome        string          `json:"nome"`
	Descrizione *string         `json:"descrizione,omitempty"`
	Gittata     *common.Gittata `json:"gittata,omitempty"`
}

// LinguaRef è il riferimento a una lingua. Range è nullo per le lingue
// normali (senza gittata) e valorizzato solo per le forme di comunicazione
// con gittata propria (es. Telepatia).
type LinguaRef struct {
	IDLingua string         `json:"lingua"`
	Range    *common.Misura `json:"range,omitempty"`
}

// PuntiEsperienza rappresenta i punti esperienza con situazione
type PuntiEsperienza struct {
	Valore     int     `json:"valore"`
	Situazione *string `json:"situazione,omitempty"`
}

// Azione rappresenta lo schema Azione dello swagger
type Azione struct {
	ID           string              `json:"id"`
	Nome         string              `json:"nome"`
	TipoElemento common.TipoElemento `json:"tipo-elemento"`
	Descrizione  *string             `json:"descrizione,omitempty"`
	TipoAzione   *string             `json:"tipo-azione,omitempty"`
	// Deprecated: non più valorizzato dalla versione 2.0, vedi ConsumoRisorsa
	ConsumoRisorsa *common.ConsumoRisorsa `json:"consumo-risorsa,omitempty"`
	Multiattacco   *Multiattacco          `json:"multiattacco,omitempty"`
	Tiro           *TiroAzione            `json:"tiro,omitempty"`
	Bersaglio      *common.Bersaglio      `json:"bersaglio,omitempty"`
}

// Multiattacco è la composizione del Multiattacco di un mostro: più
// combinazioni sono alternative tra loro, le sostituzioni indicano quale
// attacco può essere sostituito da un'altra azione.
type Multiattacco struct {
	Combinazioni []CombinazioneMultiattacco `json:"combinazioni,omitempty"`
	Sostituzioni []SostituzioneMultiattacco `json:"sostituzioni,omitempty"`
}

// CombinazioneMultiattacco è un insieme di attacchi effettuati insieme.
type CombinazioneMultiattacco struct {
	Attacchi []ElementoMultiattacco `json:"attacchi,omitempty"`
}

// SostituzioneMultiattacco: un attacco Sostituito può essere rimpiazzato
// da Sostituto.
type SostituzioneMultiattacco struct {
	Sostituito *string               `json:"sostituito,omitempty"`
	Sostituto  *ElementoMultiattacco `json:"sostituto,omitempty"`
}

// ElementoMultiattacco è un attacco (o azione) del mostro con il numero di
// volte in cui viene effettuato.
type ElementoMultiattacco struct {
	Nome      string  `json:"nome"`
	IDAttacco *string `json:"id-attacco,omitempty"`
	Numero    *int32  `json:"numero,omitempty"`
}

// TiroAzione rappresenta il tiro associato a un'azione
type TiroAzione struct {
	NumeroDadi int             `json:"numero-dadi"`
	TipoDiDado common.TipoDado `json:"tipo-di-dado"`
	Bonus      int             `json:"bonus"`
}

// AzioniLeggendarie rappresenta le azioni leggendarie del mostro
type AzioniLeggendarie struct {
	Utilizzo     []UtilizzoLeggendario `json:"utilizzo,omitempty"`
	Descrizione  *string               `json:"descrizione,omitempty"`
	ElencoAzioni []AzioneLeggendaria   `json:"elenco-azioni,omitempty"`
}

// UtilizzoLeggendario descrive quante azioni leggendarie può usare il mostro
type UtilizzoLeggendario struct {
	NumeroUtilizzi int    `json:"numero-utilizzi"`
	Situazione     string `json:"situazione"`
}

// ============================================================================
// AzioneLeggendaria — wrapper con UnmarshalJSON polimorfico
// ============================================================================

// AzioneLeggendaria è una singola azione leggendaria
type AzioneLeggendaria struct {
	ID                string                      `json:"id"`
	AzioneLeggendaria []ElementoAzioneLeggendaria `json:"azione-leggendaria,omitempty"`
}

// ElementoAzioneLeggendaria implementa il oneOf Attacco|Azione|Effetto|Cura|
// Incantesimo discriminato dal campo tipo-elemento (stesso pattern di
// effetti.Modificatore, discriminato da tipo-modificatore).
type ElementoAzioneLeggendaria struct {
	TipoElemento common.TipoElemento `json:"tipo-elemento"`
	Concreto     interface{}         `json:"-"`
}

func (e ElementoAzioneLeggendaria) MarshalJSON() ([]byte, error) {
	data, err := json.Marshal(e.Concreto)
	if err != nil {
		return nil, fmt.Errorf("MarshalJSON ElementoAzioneLeggendaria: %w", err)
	}

	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, err
	}

	tipoBytes, _ := json.Marshal(string(e.TipoElemento))
	obj["tipo-elemento"] = tipoBytes

	return json.Marshal(obj)
}

func (e *ElementoAzioneLeggendaria) UnmarshalJSON(data []byte) error {
	var base struct {
		TipoElemento common.TipoElemento `json:"tipo-elemento"`
	}
	if err := json.Unmarshal(data, &base); err != nil {
		return fmt.Errorf("UnmarshalJSON ElementoAzioneLeggendaria discriminante: %w", err)
	}

	e.TipoElemento = base.TipoElemento

	switch base.TipoElemento {
	case common.TipoElementoAttacco:
		var v effetti.Attacco
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		e.Concreto = v

	case common.TipoElementoAzione:
		var v Azione
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		e.Concreto = v

	case common.TipoElementoEffetto:
		var v effetti.Effetto
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		e.Concreto = v

	case common.TipoElementoCura:
		var v effetti.Cura
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		e.Concreto = v

	case common.TipoElementoIncantesimo:
		var v incantesimi.Incantesimo
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		e.Concreto = v

	default:
		return fmt.Errorf("tipo-elemento sconosciuto: %s", base.TipoElemento)
	}

	return nil
}
