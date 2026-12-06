package tratto

import (
	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/common/effetti"
)

// ============================================================================
// TRATTO — tipo condiviso usato da:
// - specie (specie_tratti)
// - talenti (talenti_benefici)
// - classi (classi_tratti)
// - sottoclassi (sottoclassi_tratti)
// - mostri (mostri_tratti)
// ============================================================================

// TipoAzione enum per Tratto
type TipoAzione string

const (
	TipoAzioneNessuna     TipoAzione = "Nessuna"
	TipoAzioneAzione      TipoAzione = "Azione"
	TipoAzioneAzioneBonus TipoAzione = "Azione Bonus"
	TipoAzioneReazione    TipoAzione = "Reazione"
	TipoAzioneGratuita    TipoAzione = "Azione Gratuita"
)

// TipoSorgente enum per Tratto
type TipoSorgente string

const (
	TipoSorgenteSpecie      TipoSorgente = "Specie"
	TipoSorgenteBackground  TipoSorgente = "Background"
	TipoSorgenteClasse      TipoSorgente = "Classe"
	TipoSorgenteSottoclasse TipoSorgente = "Sottoclasse"
	TipoSorgenteTalento     TipoSorgente = "Talento"
	TipoSorgenteOggetto     TipoSorgente = "Oggetto"
	TipoSorgenteIncantesimo TipoSorgente = "Incantesimo"
	TipoSorgenteCustom      TipoSorgente = "Custom"
)

// Tratto è il tipo condiviso per tutti i tratti del gioco
type Tratto struct {
	ID                  string        `json:"id"`
	Nome                string        `json:"nome"`
	Descrizione         *string       `json:"descrizione,omitempty"`
	// Sintesi: una descrizione breve per le schede da stampare (strumento
	// Schede dello Studio); non sostituisce la descrizione. Per il catalogo è
	// scritta a mano (assets/srd/sintesi_privilegi.json), non viene dall'SRD
	Sintesi             *string       `json:"sintesi,omitempty"`
	TipoAzione          *TipoAzione   `json:"tipo-azione,omitempty"`
	TipoDiSorgente      *TipoSorgente `json:"tipo-di-sorgente,omitempty"`
	IDDettaglioSorgente *string       `json:"id-dettaglio-sorgente,omitempty"`
	// RegolaMulticlasse: la regola speciale dell'SRD per il privilegio nel
	// multiclasse ("Non cumulativo", "Incantatore multiclasse", "Un solo
	// calcolo della classe armatura"); nil per tutti gli altri
	RegolaMulticlasse *string `json:"regola-multiclasse,omitempty"`
	// Livello: da che livello vale il tratto (di classe per i privilegi, del
	// personaggio per i tratti dei lignaggi); nil dove non c'è un livello
	Livello *int32 `json:"livello,omitempty"`
	// Innesco: evento che attiva il tratto (es. "quando scende a 0 punti ferita")
	Innesco *string `json:"innesco,omitempty"`
	// CondizioneApplicazione: condizione per cui i benefici sono attivi
	CondizioneApplicazione *string  `json:"condizione-applicazione,omitempty"`
	Scelte                 []Scelta `json:"scelte,omitempty"`
	// Deprecated: non più valorizzato dalla versione 2.0, vedi Risorse
	Incantesimi []IncantesimoRef     `json:"incantesimi,omitempty"`
	Attacchi    effetti.AttaccoJSONB `json:"attacchi,omitempty"`
	Effetti     effetti.EffettoJSONB `json:"effetti,omitempty"`
	Cure        effetti.CuraJSONB    `json:"cure,omitempty"`
	Azioni      []AzioneRef          `json:"azioni,omitempty"`
	Risorse     []common.Risorsa     `json:"risorse,omitempty"`
	// Prove e Ingredienti: ciò che serve per usare il tratto (le fasi con la
	// loro prova, le parti di un mostro); 6/12/2026
	Prove       []ProvaRichiesta       `json:"prove,omitempty"`
	Ingredienti []IngredienteRichiesto `json:"ingredienti,omitempty"`
}

// ProvaRichiesta è una prova da superare per usare un tratto o un'opzione
// (schema ProvaRichiesta): abilità o caratteristica, la CD (un numero, una
// formula o, se dipende da altro, a parole) e le conseguenze.
type ProvaRichiesta struct {
	Nome           *string                `json:"nome,omitempty"`
	Abilita        *common.Abilita        `json:"abilità,omitempty"`
	Caratteristica *common.Caratteristica `json:"caratteristica,omitempty"`
	CD             *int32                 `json:"cd,omitempty"`
	FormulaCD      *common.Formula        `json:"formula-cd,omitempty"`
	DescrizioneCD  *string                `json:"descrizione-cd,omitempty"`
	AlSuccesso     *string                `json:"al-successo,omitempty"`
	AlFallimento   *string                `json:"al-fallimento,omitempty"`
}

// IngredienteRichiesto è un ingrediente o un materiale che serve per usare un
// tratto o un'opzione (schema IngredienteRichiesto).
type IngredienteRichiesto struct {
	Nome                  *string              `json:"nome,omitempty"`
	Quantita              *int32               `json:"quantita,omitempty"`
	IDOggetto             *string              `json:"id-oggetto,omitempty"`
	TipoCreatura          *common.TipoCreatura `json:"tipo-creatura,omitempty"`
	IDMostro              *string              `json:"id-mostro,omitempty"`
	GiorniDiConservazione *int32               `json:"giorni-di-conservazione,omitempty"`
	Descrizione           *string              `json:"descrizione,omitempty"`
}

// IncantesimoRef è il riferimento a un incantesimo
// usato nella lista incantesimi di un Tratto
type IncantesimoRef struct {
	ID            *string `json:"id,omitempty"`
	Nome          *string `json:"nome,omitempty"`
	Livello       *int32  `json:"livello,omitempty"`
	IDIncantesimo *string `json:"id-incantesimo,omitempty"`
	Nota          *string `json:"nota,omitempty"`
	// CaratteristicaIncantatore: caratteristica da incantatore usata per
	// lanciarlo; se è a scelta del giocatore è una Scelta del tratto
	CaratteristicaIncantatore *common.Caratteristica `json:"caratteristica-incantatore,omitempty"`
	ConsumoRisorsa            *common.ConsumoRisorsa `json:"consumo-risorsa,omitempty"`
	// DalLivello: da quale livello è disponibile (di classe per i privilegi
	// di classe e sottoclasse, del personaggio per specie e talenti); nil =
	// da quando si ha il tratto
	DalLivello *int32 `json:"dal-livello,omitempty"`
}

// Scelta è una scelta del giocatore richiesta da un tratto (stile
// choices/options di D&D Beyond).
type Scelta struct {
	ID           *string `json:"id,omitempty"`
	Descrizione  *string `json:"descrizione,omitempty"`
	NumeroScelte int32   `json:"numero-scelte"`
	// "Abilità" | "Caratteristica" | "Tipo di danno" | "Lingua" | "Arma" |
	// "Utensile" | "Talento" | "Incantesimo" | "Personalizzata"
	Categoria string `json:"categoria"`
	// CategoriaTalento: per le scelte di categoria "Talento", la categoria
	// (o la sotto-categoria) di talento che il tratto chiede; assente se va
	// bene ogni talento
	CategoriaTalento *string         `json:"categoria-talento,omitempty"`
	Opzioni          []OpzioneScelta `json:"opzioni,omitempty"`
	// FiltroIncantesimi: per le scelte di categoria "Incantesimo" senza
	// opzioni, tra quali incantesimi si sceglie (livello e liste di classe)
	FiltroIncantesimi *FiltroIncantesimi `json:"filtro-incantesimi,omitempty"`
	// SostituisceIncantesimi: l'incantesimo scelto prende il posto di quelli
	// che il tratto dà già (es. un trucchetto del mago al posto di
	// prestidigitazione per l'elfo alto)
	SostituisceIncantesimi bool `json:"sostituisce-incantesimi,omitempty"`
	// ConsumoRisorsa: per le scelte di categoria "Incantesimo", la risorsa del
	// tratto che si consuma per lanciare senza slot l'incantesimo scelto
	ConsumoRisorsa *common.ConsumoRisorsa `json:"consumo-risorsa,omitempty"`
}

// FiltroIncantesimi: livello e liste di classe tra cui scegliere un incantesimo.
type FiltroIncantesimi struct {
	Livello *int32   `json:"livello,omitempty"`
	Classi  []string `json:"classi,omitempty"`
}

// OpzioneScelta è un'opzione di una Scelta con i benefici che concede: le
// stesse parti strutturate di un Tratto, più i modificatori.
type OpzioneScelta struct {
	ID           *string                `json:"id,omitempty"`
	Nome         string                 `json:"nome"`
	Descrizione  *string                `json:"descrizione,omitempty"`
	Modificatori []effetti.Modificatore `json:"modificatori,omitempty"`
	Benefici
}

// Benefici sono le parti strutturate che un Tratto dà, ripetute nelle
// opzioni (OpzioneScelta, e OpzioneDiClasse delle classi): il calcolo della
// scheda le applica allo stesso modo da qualsiasi fonte (6/12/2026).
type Benefici struct {
	Effetti     []effetti.Effetto      `json:"effetti,omitempty"`
	Attacchi    []effetti.Attacco      `json:"attacchi,omitempty"`
	Cure        []effetti.Cura         `json:"cure,omitempty"`
	Azioni      []AzioneRef            `json:"azioni,omitempty"`
	Incantesimi []IncantesimoRef       `json:"incantesimi,omitempty"`
	Risorse     []common.Risorsa       `json:"risorse,omitempty"`
	Prove       []ProvaRichiesta       `json:"prove,omitempty"`
	Ingredienti []IngredienteRichiesto `json:"ingredienti,omitempty"`
}

// AzioneRef è il riferimento a un'azione
// usato nella lista azioni di un Tratto
type AzioneRef struct {
	ID          *string `json:"id,omitempty"`
	Nome        *string `json:"nome,omitempty"`
	Descrizione *string `json:"descrizione,omitempty"`
	// i campi dello schema Azione: prima mancavano, e le azioni dei privilegi
	// degli utenti perdevano tipo di azione, costo e tiro (5/12/2026)
	TipoElemento   *string                `json:"tipo-elemento,omitempty"`
	TipoAzione     *string                `json:"tipo-azione,omitempty"`
	ConsumoRisorsa *common.ConsumoRisorsa `json:"consumo-risorsa,omitempty"`
	Tiro           *TiroAzione            `json:"tiro,omitempty"`
	Bersaglio      *common.Bersaglio      `json:"bersaglio,omitempty"`
}

// TiroAzione è il tiro di un'azione (es. 1d4).
type TiroAzione struct {
	NumeroDadi *int32  `json:"numero-dadi,omitempty"`
	TipoDiDado *string `json:"tipo-di-dado,omitempty"`
	Bonus      *int32  `json:"bonus,omitempty"`
}
