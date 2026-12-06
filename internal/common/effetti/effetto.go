package effetti

import (
	"encoding/json"
	"fmt"

	"quintaedizione.api/internal/common"
)

// ============================================================================
// EFFETTO — schema centrale usato in tratti, maestrie, condizioni, talenti
// ============================================================================

// Effetto rappresenta un effetto con modificatori tipizzati
type Effetto struct {
	ID           *string                    `json:"id,omitempty"`
	Nome         *string                    `json:"nome,omitempty"`
	TipoElemento common.TipoElemento        `json:"tipo-elemento"`
	Descrizione  *string                    `json:"descrizione,omitempty"`
	Link         *common.LinkEffetto        `json:"link,omitempty"`
	SiApplicaA   []common.SiApplicaAEffetto `json:"si-applica-a,omitempty"`
	Durata       *common.Durata             `json:"durata,omitempty"`
	// CondizioneApplicazione: condizione per cui l'effetto è attivo (es.
	// "mentre l'ira è in atto")
	CondizioneApplicazione *string `json:"condizione-applicazione,omitempty"`
	// LivelloCondizione: per le condizioni cumulative (Indebolimento),
	// l'effetto vale a questo livello della condizione
	LivelloCondizione *int32 `json:"livello-condizione,omitempty"`
	// Momento: "Immediato" | "Inizio turno bersaglio" | "Fine turno
	// bersaglio" | "Inizio turno sorgente" | "Fine turno sorgente"
	Momento        *string                `json:"momento,omitempty"`
	ConsumoRisorsa *common.ConsumoRisorsa `json:"consumo-risorsa,omitempty"`
	// Danni: danni continui (con Momento) o extra condizionali (con
	// CondizioneApplicazione)
	Danni            []common.Danno           `json:"danni,omitempty"`
	MovimentoForzato *common.MovimentoForzato `json:"movimento-forzato,omitempty"`
	Modificatori     []Modificatore           `json:"modificatori,omitempty"`
	// Bersaglio: chi riceve l'effetto (assente = chi lo possiede)
	Bersaglio *common.Bersaglio `json:"bersaglio,omitempty"`
	// Innesco: l'evento che attiva l'effetto
	Innesco *common.InnescoEffetto `json:"innesco,omitempty"`
	// Attiva: gli effetti (per nome o id) che questo effetto attiva
	Attiva []string `json:"attiva,omitempty"`
}

// ============================================================================
// MODIFICATORE — wrapper con UnmarshalJSON polimorfico
// ============================================================================

// Modificatore è un wrapper che implementa il parsing polimorfico
// dei 22 tipi di modificatore tramite campo "tipo-modificatore"
type Modificatore struct {
	TipoModificatore TipoModificatore `json:"tipo-modificatore"`
	Concreto         interface{}      `json:"-"`
	// Concreto viene popolato dall'UnmarshalJSON in base a TipoModificatore
}

func (m Modificatore) MarshalJSON() ([]byte, error) {
	// Serializza il tipo concreto come oggetto flat
	// aggiungendo il campo discriminante
	data, err := json.Marshal(m.Concreto)
	if err != nil {
		return nil, fmt.Errorf("MarshalJSON Modificatore: %w", err)
	}

	// Inserisci il campo tipo-modificatore nel JSON risultante
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, err
	}

	tipoBytes, _ := json.Marshal(string(m.TipoModificatore))
	obj["tipo-modificatore"] = tipoBytes

	return json.Marshal(obj)
}

func (m *Modificatore) UnmarshalJSON(data []byte) error {
	// Prima leggi il discriminante
	var base struct {
		TipoModificatore TipoModificatore `json:"tipo-modificatore"`
	}
	if err := json.Unmarshal(data, &base); err != nil {
		return fmt.Errorf("UnmarshalJSON Modificatore discriminante: %w", err)
	}

	m.TipoModificatore = base.TipoModificatore

	// Poi deserializza nel tipo concreto
	switch base.TipoModificatore {
	case TipoModValoreTotaleCaratteristica:
		var v ModificatoreValoreTotaleCaratteristica
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModBonusCaratteristica:
		var v ModificatoreBonusCaratteristica
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModVantaggioSvantaggio:
		var v ModificatoreVantaggioSvantaggio
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModClasseArmatura:
		var v ModificatoreClasseArmatura
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModDifesa:
		var v ModificatoreDifesa
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModCondizione:
		var v ModificatoreCondizione
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModSlotArmonizzazione:
		var v ModificatoreSlotArmonizzazione
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModSenso:
		var v ModificatoreSenso
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModPuntiVitaMassimi:
		var v ModificatorePuntiVitaMassimi
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModIniziativa:
		var v ModificatoreIniziativa
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModLingua:
		var v ModificatoreLingua
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModCompetenzaTiroSalvezza:
		var v ModificatoreCompetenzaTiroSalvezza
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModCompetenzaAbilita:
		var v ModificatoreCompetenzaAbilita
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModCompetenzaArma:
		var v ModificatoreCompetenzaArma
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModCompetenzaArmatura:
		var v ModificatoreCompetenzaArmatura
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModCompetenzaUtensile:
		var v ModificatoreCompetenzaUtensile
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModValoreTiroSalvezza:
		var v ModificatoreValoreTiroSalvezza
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModAbilita:
		var v ModificatoreAbilita
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModGlobaleClasseDifficoltaTiroIncantesimi:
		var v ModificatoreGlobaleClasseDifficoltaIncantesimiTiroPerColpireIncantesimi
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModGlobaleTiroPerColpireArma:
		var v ModificatoreGlobaleTiroPerColpireArma
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModClasseDifficoltaCustom:
		var v ModificatoreClasseDifficoltaCustom
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModVelocita:
		var v ModificatoreVelocita
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModTiro:
		var v ModificatoreTiro
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModDanno:
		var v ModificatoreDanno
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModClasseArmaturaBase:
		var v ModificatoreClasseArmaturaBase
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModAttacchiExtra:
		var v ModificatoreAttacchiExtra
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModCritico:
		var v ModificatoreCritico
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModEsitoAutomatico:
		var v ModificatoreEsitoAutomatico
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModRestrizione:
		var v ModificatoreRestrizione
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	case TipoModIncantesimo:
		var v ModificatoreIncantesimo
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		m.Concreto = v

	default:
		return fmt.Errorf("tipo-modificatore sconosciuto: %s", base.TipoModificatore)
	}

	return nil
}

// ============================================================================
// ATTACCO — usato in Tratto.Attacchi e EffettoIncantesimo
// ============================================================================

// TipoAttacco enum
type TipoAttacco string

const (
	TipoAttaccoMelee                   TipoAttacco = "Melee"
	TipoAttaccoDistanza                TipoAttacco = "Distanza"
	TipoAttaccoIncantesimo             TipoAttacco = "Incantesimo"
	TipoAttaccoTiroSalvezza            TipoAttacco = "Tiro Salvezza"
	TipoAttaccoTiroSalvezzaIncantesimo TipoAttacco = "Tiro Salvezza Incantesimo"
)

// TipoAzioneAttacco enum
type TipoAzioneAttacco string

const (
	AzioneAttaccoAzione         TipoAzioneAttacco = "Azione"
	AzioneAttaccoAzioneBonus    TipoAzioneAttacco = "Azione Bonus"
	AzioneAttaccoReazione       TipoAzioneAttacco = "Reazione"
	AzioneAttaccoAzioneGratuita TipoAzioneAttacco = "Azione Gratuita"
)

// TipoCompetenza enum — per Attacco
type TipoCompetenza string

const (
	CompetenzaAutomatica   TipoCompetenza = "Automatica"
	CompetenzaNon          TipoCompetenza = "Non Competenza"
	CompetenzaMezza        TipoCompetenza = "Mezza Competenza"
	CompetenzaBase         TipoCompetenza = "Competenza"
	CompetenzaExpertiseAtt TipoCompetenza = "Expertise"
)

// TipoAreaEffetto enum
type TipoAreaEffetto string

const (
	AreaLinea      TipoAreaEffetto = "linea"
	AreaCono       TipoAreaEffetto = "cono"
	AreaCubo       TipoAreaEffetto = "cubo"
	AreaMuro       TipoAreaEffetto = "muro"
	AreaSfera      TipoAreaEffetto = "sfera"
	AreaCilindro   TipoAreaEffetto = "cilindro"
	AreaEmisfera   TipoAreaEffetto = "emisfera"
	AreaQuadrato   TipoAreaEffetto = "quadrato"
	AreaEmanazione TipoAreaEffetto = "emanazione"
)

// Attacco rappresenta uno schema Attacco completo
type Attacco struct {
	ID                      string                 `json:"id,omitempty"`
	Nome                    *string                `json:"nome,omitempty"`
	TipoElemento            common.TipoElemento    `json:"tipo-elemento"`
	Descrizione             *string                `json:"descrizione,omitempty"`
	Tipo                    TipoAttacco            `json:"tipo"`
	TipoDiAzione            *TipoAzioneAttacco     `json:"tipo-di-azione,omitempty"`
	ColpisceAutomaticamente bool                   `json:"colpisce-automaticamente"`
	HaPortata               bool                   `json:"ha-portata"`
	TipoCompetenza          *TipoCompetenza        `json:"tipo-competenza,omitempty"`
	Bonus                   *int32                 `json:"bonus,omitempty"`
	Gittata                 *common.Gittata        `json:"gittata,omitempty"`
	FormaAreaEffetto        *TipoAreaEffetto       `json:"forma-area-effetto,omitempty"`
	DimensioneAreaEffetto   *common.Misura         `json:"dimensione-area-effetto,omitempty"`
	CaratteristicaAssociata *common.Caratteristica `json:"caratteristica-associata,omitempty"`
	// Deprecated: non più valorizzato dalla versione 2.0, vedi ConsumoRisorsa
	EffettoAttacco *EffettoAttaccoJSONB `json:"effetto-attacco,omitempty"`
	// Portata degli attacchi in mischia; Gittata continua a replicarla
	// (minima 0, massima = portata) per compatibilità
	Portata          *common.Misura         `json:"portata,omitempty"`
	ConsumoRisorsa   *common.ConsumoRisorsa `json:"consumo-risorsa,omitempty"`
	EffettiAlColpo   []EffettoAlColpo       `json:"effetti-al-colpo,omitempty"`
	DannoAlternativo *DannoAlternativo      `json:"danno-alternativo,omitempty"`
	Bersaglio        *common.Bersaglio      `json:"bersaglio,omitempty"`
}

// DannoAlternativo sostituisce effetto-attacco in una situazione specifica
// (es. "o 11 (2d8 + 2) danni necrotici se l'orda è sanguinante").
type DannoAlternativo struct {
	Danno      []common.Danno `json:"danno,omitempty"`
	Condizione *string        `json:"condizione,omitempty"`
}

// EffettoAlColpo è il oneOf Effetto | TiroSalvezzaEffetto di
// Attacco.effetti-al-colpo. Senza discriminante: i due schemi non
// condividono chiavi required, si riconosce dalla presenza di
// "tiro-salvezza" (stesso criterio di EffettoTSTipo con "tipo-di-danno").
type EffettoAlColpo struct {
	Effetto      *Effetto
	TiroSalvezza *TiroSalvezzaEffetto
}

func (e EffettoAlColpo) MarshalJSON() ([]byte, error) {
	if e.TiroSalvezza != nil {
		return json.Marshal(e.TiroSalvezza)
	}
	if e.Effetto != nil {
		return json.Marshal(e.Effetto)
	}
	return []byte("null"), nil
}

func (e *EffettoAlColpo) UnmarshalJSON(data []byte) error {
	var probe struct {
		TiroSalvezza json.RawMessage `json:"tiro-salvezza"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return fmt.Errorf("UnmarshalJSON EffettoAlColpo probe: %w", err)
	}
	if probe.TiroSalvezza != nil {
		var tse TiroSalvezzaEffetto
		if err := json.Unmarshal(data, &tse); err != nil {
			return fmt.Errorf("UnmarshalJSON EffettoAlColpo TiroSalvezzaEffetto: %w", err)
		}
		e.TiroSalvezza = &tse
		return nil
	}
	var ef Effetto
	if err := json.Unmarshal(data, &ef); err != nil {
		return fmt.Errorf("UnmarshalJSON EffettoAlColpo Effetto: %w", err)
	}
	e.Effetto = &ef
	return nil
}

// ============================================================================
// TIRO SALVEZZA EFFETTO
// ============================================================================

// TiroSalvezzaEffetto descrive un effetto con tiro salvezza
type TiroSalvezzaEffetto struct {
	ID               *string             `json:"id,omitempty"`
	Link             *common.LinkEffetto `json:"link,omitempty"`
	ClasseDifficolta *int32              `json:"classe-difficoltà,omitempty"`
	// CDFormula: CD calcolata (es. 8 + Costituzione + bonus di competenza)
	CDFormula    *common.Formula       `json:"cd-formula,omitempty"`
	TiroSalvezza common.Caratteristica `json:"tiro-salvezza"`
	// DanniAlSuccesso: "Nessuno" | "Metà" | "Pieni"
	DanniAlSuccesso *string                         `json:"danni-al-successo,omitempty"`
	Ripetizione     *common.RipetizioneTiroSalvezza `json:"ripetizione,omitempty"`
	Successo        SuccessoFallimentoTiroSalvezza  `json:"successo"`
	Fallimento      SuccessoFallimentoTiroSalvezza  `json:"fallimento"`
}

// SuccessoFallimentoTiroSalvezza descrive l'esito di un TS
type SuccessoFallimentoTiroSalvezza struct {
	Descrizione *string         `json:"descrizione,omitempty"`
	Effetto     []EffettoTSTipo `json:"effetto,omitempty"`
}

// EffettoTSTipo è oneOf Danno | Effetto (swagger: nessuna chiave wrapper,
// i due schemi compaiono flat nell'array "effetto"). Discriminante
// implicito: se l'oggetto ha "tipo-di-danno" → Danno, altrimenti →
// Effetto (i due schemi non condividono chiavi required).
type EffettoTSTipo struct {
	Danno   *common.Danno
	Effetto *Effetto
}

func (e EffettoTSTipo) MarshalJSON() ([]byte, error) {
	if e.Danno != nil {
		return json.Marshal(e.Danno)
	}
	if e.Effetto != nil {
		return json.Marshal(e.Effetto)
	}
	return []byte("null"), nil
}

func (e *EffettoTSTipo) UnmarshalJSON(data []byte) error {
	var probe struct {
		TipoDiDanno json.RawMessage `json:"tipo-di-danno"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return fmt.Errorf("UnmarshalJSON EffettoTSTipo probe: %w", err)
	}
	if probe.TipoDiDanno != nil {
		var d common.Danno
		if err := json.Unmarshal(data, &d); err != nil {
			return fmt.Errorf("UnmarshalJSON EffettoTSTipo Danno: %w", err)
		}
		e.Danno = &d
		return nil
	}
	var ef Effetto
	if err := json.Unmarshal(data, &ef); err != nil {
		return fmt.Errorf("UnmarshalJSON EffettoTSTipo Effetto: %w", err)
	}
	e.Effetto = &ef
	return nil
}

// ============================================================================
// CURA
// ============================================================================

// Cura rappresenta una cura (o la concessione di punti ferita temporanei)
type Cura struct {
	ID             *string                `json:"id,omitempty"`
	Nome           *string                `json:"nome,omitempty"`
	Descrizione    *string                `json:"descrizione,omitempty"`
	TipoElemento   common.TipoElemento    `json:"tipo-elemento"`
	NumeroDiDadi   *int32                 `json:"numero-di-dadi,omitempty"`
	TipoDiDado     *common.TipoDado       `json:"tipo-di-dado,omitempty"`
	Bonus          *int32                 `json:"bonus,omitempty"`
	Caratteristica *common.Caratteristica `json:"caratteristica-associata,omitempty"`
	// Valore: quantità non esprimibile con dadi/bonus/caratteristica (es.
	// "pari al doppio del livello"); se presente prevale sugli altri campi
	Valore                *common.Formula           `json:"valore,omitempty"`
	PuntiFeritaTemporanei *bool                     `json:"punti-ferita-temporanei,omitempty"`
	Scalatura             []common.ScalaturaLivello `json:"scalatura,omitempty"`
	ConsumoRisorsa        *common.ConsumoRisorsa    `json:"consumo-risorsa,omitempty"`
	// TipoDiAzione: "Azione" | "Azione Bonus" | "Reazione" | "Azione Gratuita"
	// (era nello swagger ma non qui: una cura di un contenuto dell'utente lo perdeva)
	TipoDiAzione *string           `json:"tipo-di-azione,omitempty"`
	Bersaglio    *common.Bersaglio `json:"bersaglio,omitempty"`
}

// ============================================================================
// EFFETTO INCANTESIMO
// ============================================================================

// IndicatoreSlotLivello enum
type IndicatoreSlotLivello string

const (
	IndicatoreLivelloPersonaggio IndicatoreSlotLivello = "livello personaggio"
	IndicatoreSlotIncantesimo    IndicatoreSlotLivello = "slot incantesimo"
)

// SlotLivello descrive a quale livello/slot si applica l'effetto
type SlotLivello struct {
	Indicatore IndicatoreSlotLivello `json:"indicatore"`
	Valore     int32                 `json:"valore"`
}

// EffettoIncantesimo descrive l'effetto di un incantesimo per slot/livello
type EffettoIncantesimo struct {
	SlotOLivelloIncantesimo *SlotLivello   `json:"slot-o-livello-incantesimo,omitempty"`
	RipetizioneEffetto      *int32         `json:"ripetizione-effetto,omitempty"`
	Effetti                 []EffettoSpell `json:"effetti,omitempty"`
}

// EffettoSpell implementa il oneOf Attacco | TiroSalvezzaEffetto | Cura |
// Effetto discriminato dal campo tipo-effetto-spell (stesso pattern di
// Modificatore in questo file e di mostri.ElementoAzioneLeggendaria). Valori
// del discriminatore: "attacco", "tiro-salvezza", "cura", "effetto".
type EffettoSpell struct {
	TipoEffettoSpell string      `json:"tipo-effetto-spell"`
	Concreto         interface{} `json:"-"`
}

func (e EffettoSpell) MarshalJSON() ([]byte, error) {
	data, err := json.Marshal(e.Concreto)
	if err != nil {
		return nil, fmt.Errorf("MarshalJSON EffettoSpell: %w", err)
	}

	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, err
	}

	tipoBytes, _ := json.Marshal(e.TipoEffettoSpell)
	obj["tipo-effetto-spell"] = tipoBytes

	return json.Marshal(obj)
}

func (e *EffettoSpell) UnmarshalJSON(data []byte) error {
	var base struct {
		TipoEffettoSpell string `json:"tipo-effetto-spell"`
	}
	if err := json.Unmarshal(data, &base); err != nil {
		return fmt.Errorf("UnmarshalJSON EffettoSpell discriminante: %w", err)
	}

	e.TipoEffettoSpell = base.TipoEffettoSpell

	switch base.TipoEffettoSpell {
	case "attacco":
		var v Attacco
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		e.Concreto = v

	case "tiro-salvezza":
		var v TiroSalvezzaEffetto
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		e.Concreto = v

	case "cura":
		var v Cura
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		e.Concreto = v

	case "effetto":
		var v Effetto
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		e.Concreto = v

	default:
		return fmt.Errorf("tipo-effetto-spell sconosciuto: %s", base.TipoEffettoSpell)
	}

	return nil
}
