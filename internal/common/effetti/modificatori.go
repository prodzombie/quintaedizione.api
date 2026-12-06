package effetti

import "quintaedizione.api/internal/common"

// ============================================================================
// MODIFICATORE — oneOf tra 22 tipi dallo swagger
// Usiamo una struct unificata con campo discriminante "tipo-modificatore"
// per gestire in modo type-safe il salvataggio/lettura da JSONB
// ============================================================================

// TipoModificatore discrimina il tipo concreto del modificatore
type TipoModificatore string

const (
	TipoModValoreTotaleCaratteristica             TipoModificatore = "TipoModValoreTotaleCaratteristica"
	TipoModBonusCaratteristica                    TipoModificatore = "TipoModBonusCaratteristica"
	TipoModVantaggioSvantaggio                    TipoModificatore = "TipoModVantaggioSvantaggio"
	TipoModClasseArmatura                         TipoModificatore = "TipoModClasseArmatura"
	TipoModDifesa                                 TipoModificatore = "TipoModDifesa"
	TipoModCondizione                             TipoModificatore = "TipoModCondizione"
	TipoModSlotArmonizzazione                     TipoModificatore = "TipoModSlotArmonizzazione"
	TipoModSenso                                  TipoModificatore = "TipoModSenso"
	TipoModPuntiVitaMassimi                       TipoModificatore = "TipoModPuntiVitaMassimi"
	TipoModIniziativa                             TipoModificatore = "TipoModIniziativa"
	TipoModLingua                                 TipoModificatore = "TipoModLingua"
	TipoModCompetenzaTiroSalvezza                 TipoModificatore = "TipoModCompetenzaTiroSalvezza"
	TipoModCompetenzaAbilita                      TipoModificatore = "TipoModCompetenzaAbilita"
	TipoModCompetenzaArma                         TipoModificatore = "TipoModCompetenzaArma"
	TipoModCompetenzaArmatura                     TipoModificatore = "TipoModCompetenzaArmatura"
	TipoModCompetenzaUtensile                     TipoModificatore = "TipoModCompetenzaUtensile"
	TipoModValoreTiroSalvezza                     TipoModificatore = "TipoModValoreTiroSalvezza"
	TipoModAbilita                                TipoModificatore = "TipoModAbilita"
	TipoModGlobaleClasseDifficoltaTiroIncantesimi TipoModificatore = "TipoModGlobaleClasseDifficoltaTiroIncantesimi"
	TipoModGlobaleTiroPerColpireArma              TipoModificatore = "TipoModGlobaleTiroPerColpireArma"
	TipoModClasseDifficoltaCustom                 TipoModificatore = "TipoModClasseDifficoltaCustom"
	TipoModVelocita                               TipoModificatore = "TipoModVelocita"
	TipoModTiro                                   TipoModificatore = "TipoModTiro"
	TipoModDanno                                  TipoModificatore = "TipoModDanno"
	TipoModClasseArmaturaBase                     TipoModificatore = "TipoModClasseArmaturaBase"
	TipoModAttacchiExtra                          TipoModificatore = "TipoModAttacchiExtra"
	TipoModCritico                                TipoModificatore = "TipoModCritico"
	TipoModEsitoAutomatico                        TipoModificatore = "TipoModEsitoAutomatico"
	TipoModRestrizione                            TipoModificatore = "TipoModRestrizione"
	TipoModIncantesimo                            TipoModificatore = "TipoModIncantesimo"
)

// AllTipoModificatore restituisce tutti i valori validi per TipoModificatore
// (enum TipoModificatore dello swagger).
func AllTipoModificatore() []TipoModificatore {
	return []TipoModificatore{
		TipoModValoreTotaleCaratteristica, TipoModBonusCaratteristica, TipoModVantaggioSvantaggio,
		TipoModClasseArmatura, TipoModDifesa, TipoModCondizione, TipoModSlotArmonizzazione,
		TipoModSenso, TipoModPuntiVitaMassimi, TipoModIniziativa, TipoModLingua,
		TipoModCompetenzaTiroSalvezza, TipoModCompetenzaAbilita, TipoModCompetenzaArma,
		TipoModCompetenzaArmatura, TipoModCompetenzaUtensile, TipoModValoreTiroSalvezza,
		TipoModAbilita, TipoModGlobaleClasseDifficoltaTiroIncantesimi, TipoModGlobaleTiroPerColpireArma,
		TipoModClasseDifficoltaCustom, TipoModVelocita, TipoModTiro, TipoModDanno,
		TipoModClasseArmaturaBase, TipoModAttacchiExtra, TipoModCritico,
		TipoModEsitoAutomatico, TipoModRestrizione, TipoModIncantesimo,
	}
}

// ============================================================================
// TIPI CONCRETI DI MODIFICATORE
// ============================================================================

// ModificatoreValoreTotaleCaratteristica modifica il valore totale
// di una caratteristica (es: imposta FOR a 20)
type ModificatoreValoreTotaleCaratteristica struct {
	Caratteristica common.Caratteristica `json:"caratteristica"`
	TipoModifica   common.TipoModifica   `json:"tipo-modifica"`
	Valore         int32                 `json:"valore"`
}

// ModificatoreBonusCaratteristica aggiunge un bonus al punteggio
// di una caratteristica (es: +2 a Destrezza)
type ModificatoreBonusCaratteristica struct {
	Caratteristica common.Caratteristica `json:"caratteristica"`
	Valore         int32                 `json:"valore"`
	// Massimo: tetto del punteggio dopo l'aumento ("fino a un massimo di 25")
	Massimo *int32 `json:"massimo,omitempty"`
}

// ModificatoreVantaggioSvantaggio: come nello swagger, il dettaglio è
// annidato sotto "vantaggio-svantaggio" (prima era piatto e non
// corrispondeva allo schema).
type ModificatoreVantaggioSvantaggio struct {
	VantaggioSvantaggio VantaggioSvantaggio `json:"vantaggio-svantaggio"`
}

// VantaggioSvantaggio applica vantaggio o svantaggio
// a un tipo specifico di tiro con dettaglio polimorfico
type VantaggioSvantaggio struct {
	Tipo       common.TipoVantaggioSvantaggio `json:"tipo"`
	Dettaglio  VantaggioSvantaggioDettaglio   `json:"dettaglio"`
	Situazione *string                        `json:"situazione,omitempty"`
	// Soggetto: "proprio" (default se assente) | "contro" — i tiri effettuati
	// dalle altre creature contro chi ha l'effetto ("i tiri per colpire
	// contro il personaggio dispongono di vantaggio")
	Soggetto *string `json:"soggetto,omitempty"`
	// DistanzaMassima: vale solo se chi tira è entro questa distanza (Prono)
	DistanzaMassima *common.Misura `json:"distanza-massima,omitempty"`
}

// VantaggioSvantaggioDettaglio discrimina il dettaglio con si-applica-a
type VantaggioSvantaggioDettaglio struct {
	SiApplicaA common.SiApplicaA `json:"si-applica-a"`

	// Per prova di abilità
	AbilitaBersaglio *string `json:"abilità-bersaglio,omitempty"`
	// "Tutte" | Abilita

	// Per tiro per colpire
	TiroPerColpireBersaglio *common.TipoTiroPerColpireBersaglio `json:"tiro-per-colpire-bersaglio,omitempty"`

	// Per tiro salvezza e prova di caratteristica
	CaratteristicaBersaglio *string `json:"caratteristica-bersaglio,omitempty"`
	// "Tutte" | Caratteristica
}

// ModificatoreClasseArmatura modifica la classe armatura
type ModificatoreClasseArmatura struct {
	TipoModifica common.TipoModifica `json:"tipo-modifica"`
	Valore       int32               `json:"valore"`
}

// ModificatoreDifesa aggiunge resistenza/immunità/vulnerabilità
// a un tipo di danno o condizione
type ModificatoreDifesa struct {
	Tipo   common.TipoDifesa           `json:"tipo"`
	Difesa ModificatoreDifesaDettaglio `json:"difesa"`
}

// ModificatoreDifesaDettaglio discrimina Danno vs Condizione
type ModificatoreDifesaDettaglio struct {
	Categoria common.CategoriaDannoCondizione `json:"categoria"`
	// Per Danno ("Tutti" per "a tutti i danni")
	TipoDanno *common.ElencoTipoDanno `json:"tipo-di-danno,omitempty"`
	// Con "Tutti": i tipi di danno esclusi, e l'eccezione che non è un tipo
	// di danno ("quelli subiti dalla luce del sole")
	Eccetto            []common.ElencoTipoDanno `json:"eccetto,omitempty"`
	EccettoDescrizione *string                  `json:"eccetto-descrizione,omitempty"`
	// Per Condizione
	Condizione *common.ElencoCondizioni `json:"tipo-di-condizione,omitempty"`
}

// ModificatoreCondizione aggiunge o rimuove una condizione
type ModificatoreCondizione struct {
	TipoModifica common.TipoModifica     `json:"tipo-modifica"` // "Aggiunta" | "Rimozione"
	Condizione   common.ElencoCondizioni `json:"condizione"`
	// CDFuga: CD per sfuggire ad Afferrato/Trattenuto ("CD 14 per sfuggire")
	CDFuga *int32 `json:"cd-fuga,omitempty"`
	// Livelli: livelli di Indebolimento aggiunti o rimossi
	Livelli *int32 `json:"livelli,omitempty"`
}

// ModificatoreSlotArmonizzazione modifica il numero di slot armonizzazione
type ModificatoreSlotArmonizzazione struct {
	TipoModifica common.TipoModifica `json:"tipo-modifica"`
	Valore       int32               `json:"valore"`
}

// ModificatoreSenso aggiunge o modifica un senso (es: scurovisione); come
// nello swagger, il senso è annidato sotto "senso"
type ModificatoreSenso struct {
	Senso SensoModificatore `json:"senso"`
}

// SensoModificatore è lo schema Senso dello swagger
type SensoModificatore struct {
	ID          *string         `json:"id,omitempty"`
	Nome        string          `json:"nome"`
	Descrizione *string         `json:"descrizione,omitempty"`
	Gittata     *common.Gittata `json:"gittata,omitempty"`
}

// ModificatorePuntiVitaMassimi modifica i PV massimi
type ModificatorePuntiVitaMassimi struct {
	PuntiVita int32 `json:"punti-vita"`
	// PerLivello: PF massimi aggiunti per ogni livello del personaggio
	PerLivello *int32 `json:"per-livello,omitempty"`
}

// ModificatoreIniziativa modifica il bonus all'iniziativa
type ModificatoreIniziativa struct {
	Iniziativa int32 `json:"iniziativa"`
	// TipoModifica: "somma" (default) | "scambio" | "prima posizione" |
	// "ultima posizione" | "vantaggio" | "svantaggio"
	TipoModifica *string `json:"tipo-modifica,omitempty"`
	// Valore: il bonus quando dipende da un valore (con somma)
	Valore *common.Formula `json:"valore,omitempty"`
}

// ModificatoreLingua aggiunge la conoscenza di una lingua; come nello
// swagger, la lingua è annidata sotto "lingua"
type ModificatoreLingua struct {
	Lingua LinguaModificatore `json:"lingua"`
}

// LinguaModificatore è lo schema Lingua dello swagger
type LinguaModificatore struct {
	ID          *string `json:"id,omitempty"`
	Nome        *string `json:"nome,omitempty"`
	Descrizione *string `json:"descrizione,omitempty"`
}

// ModificatoreCompetenzaTiroSalvezza modifica la competenza
// in un tiro salvezza di caratteristica
type ModificatoreCompetenzaTiroSalvezza struct {
	Caratteristica common.Caratteristica `json:"caratteristica"`
	Competenza     common.Competenza     `json:"competenza"`
}

// ModificatoreCompetenzaAbilita modifica la competenza
// in un'abilità specifica
type ModificatoreCompetenzaAbilita struct {
	Abilita    common.AbilitaStruct `json:"abilità"`
	Competenza common.Competenza    `json:"competenza"`
}

// ModificatoreCompetenzaArma modifica la competenza con un'arma
type ModificatoreCompetenzaArma struct {
	IDArma     string            `json:"id-arma"`
	Competenza common.Competenza `json:"competenza"`
}

// ModificatoreCompetenzaArmatura modifica la competenza con un'armatura
type ModificatoreCompetenzaArmatura struct {
	IDArmatura string            `json:"id-armatura"`
	Competenza common.Competenza `json:"competenza"`
}

// ModificatoreCompetenzaUtensile modifica la competenza con un utensile
type ModificatoreCompetenzaUtensile struct {
	IDUtensile string            `json:"id-utensile"`
	Competenza common.Competenza `json:"competenza"`
}

// ModificatoreValoreTiroSalvezza modifica il valore numerico
// di un tiro salvezza
type ModificatoreValoreTiroSalvezza struct {
	Caratteristica common.Caratteristica `json:"caratteristica"`
	TipoModifica   common.TipoModifica   `json:"tipo-modifica"`
	Valore         int32                 `json:"valore"`
}

// ModificatoreAbilita modifica il valore numerico di un'abilità
type ModificatoreAbilita struct {
	Abilita common.AbilitaStruct `json:"abilità"`
	Valore  int32                `json:"valore"`
}

// ModificatoreGlobaleClasseDifficoltaIncantesimiTiroPerColpireIncantesimi
// modifica globalmente CD o tiro per colpire degli incantesimi
type ModificatoreGlobaleClasseDifficoltaIncantesimiTiroPerColpireIncantesimi struct {
	Tipo   common.TipoModificatoreGlobaleIncantesimo `json:"tipo"`
	Valore int32                                     `json:"valore"`
}

// ModificatoreGlobaleTiroPerColpireArma modifica il tiro per colpire
// per un tipo di arma (Melee, Distanza, Tutte)
type ModificatoreGlobaleTiroPerColpireArma struct {
	Tipo                common.TipoTiroPerColpireBersaglio `json:"tipo"`
	BonusTiroPerColpire int32                              `json:"bonus-tiro-per-colpire"`
}

// ModificatoreClasseDifficoltaCustom modifica una CD personalizzata
type ModificatoreClasseDifficoltaCustom struct {
	Nome         string              `json:"nome"`
	TipoModifica common.TipoModifica `json:"tipo-modifica"`
	Valore       int32               `json:"valore"`
}

// ModificatoreVelocita modifica la velocità per un tipo di movimento.
// Valore è float64 (a differenza degli altri Modificatore*, int32): i bonus
// di velocità in metri possono essere frazionari (es. "4,5 m").
type ModificatoreVelocita struct {
	Tipo         common.TipoVelocita `json:"tipo"`
	TipoModifica common.TipoModifica `json:"tipo-modifica"`
	Valore       float64             `json:"valore"`
}

// ModificatoreTiro aggiunge o sottrae un valore fisso o a dadi a un tipo di
// tiro (es. Benedizione: +1d4 a tiri per colpire e tiri salvezza; Anatema:
// -1d4; Mantello della protezione: +1 ai tiri salvezza).
type ModificatoreTiro struct {
	// "tiro per colpire" | "tiro salvezza" | "prova di caratteristica" |
	// "prova di abilità" | "tiro iniziativa" | "tiro salvezza contro morte"
	SiApplicaA []string `json:"si-applica-a"`
	// solo tiri per colpire: "Tutti" | "Melee" | "Distanza" | "Arma" | "Incantesimo"
	TipoAttacco *string `json:"tipo-attacco,omitempty"`
	// solo tiri salvezza e prove di caratteristica: "Tutte" | Caratteristica
	Caratteristica *string        `json:"caratteristica,omitempty"`
	Valore         common.Formula `json:"valore"`
	Sottrazione    *bool          `json:"sottrazione,omitempty"`
}

// ModificatoreDanno aggiunge danni (es. danni dell'ira, +2 ai danni dei
// Bracciali dell'arciere).
type ModificatoreDanno struct {
	Valore      common.Formula       `json:"valore"`
	TipoDiDanno []common.TipiDiDanno `json:"tipo-di-danno,omitempty"`
	// "Tutti" | "Arma" | "Melee" | "Distanza" | "Incantesimo" | "Colpo senz'armi"
	SiApplicaA            *string                `json:"si-applica-a,omitempty"`
	CaratteristicaAttacco *common.Caratteristica `json:"caratteristica-attacco,omitempty"`
}

// ModificatoreClasseArmaturaBase imposta una CA base calcolata (es. Difesa
// senza armatura: 10 + Destrezza + Costituzione).
type ModificatoreClasseArmaturaBase struct {
	ValoreBase      int32                   `json:"valore-base"`
	Caratteristiche []common.Caratteristica `json:"caratteristiche,omitempty"`
	ConsenteScudo   *bool                   `json:"consente-scudo,omitempty"`
	// AncheConArmatura: vale anche con un'armatura indossata, se dà di più
	AncheConArmatura *bool `json:"anche-con-armatura,omitempty"`
}

// ModificatoreAttacchiExtra: numero di attacchi con l'azione di Attacco.
type ModificatoreAttacchiExtra struct {
	NumeroAttacchi int32 `json:"numero-attacchi"`
}

// ModificatoreCritico: valore minimo del d20 per un colpo critico.
type ModificatoreCritico struct {
	ValoreMinimo int32 `json:"valore-minimo"`
	// "Tutti" | "Arma" | "Colpo senz'armi" | "Incantesimo"
	SiApplicaA *string `json:"si-applica-a,omitempty"`
	// Soggetto: "proprio" (default) | "contro" (i tiri contro il bersaglio)
	Soggetto *string `json:"soggetto,omitempty"`
}

// ModificatoreIncantesimo cambia come si lancia un incantesimo preciso o un
// gruppo (scuole, livelli, lista di una classe): tempo di lancio, gittata,
// componenti, concentrazione.
type ModificatoreIncantesimo struct {
	IDIncantesimo         *string        `json:"id-incantesimo,omitempty"`
	Scuole                []string       `json:"scuole,omitempty"`
	Livelli               []int32        `json:"livelli,omitempty"`
	IDClasseLista         *string        `json:"id-classe-lista,omitempty"`
	TempoDiLancio         *string        `json:"tempo-di-lancio,omitempty"`
	GittataMoltiplicatore *float64       `json:"gittata-moltiplicatore,omitempty"`
	Gittata               *common.Misura `json:"gittata,omitempty"`
	ComponentiTolte       []string       `json:"componenti-tolte,omitempty"`
	Concentrazione        *bool          `json:"concentrazione,omitempty"`
	Descrizione           *string        `json:"descrizione,omitempty"`
}

// ModificatoreEsitoAutomatico: esito deciso senza tirare (es. Paralizzato:
// fallimento automatico dei tiri salvezza su Forza e Destrezza; colpo critico
// automatico per chi lo colpisce da entro 1,5 metri, con Soggetto "contro").
type ModificatoreEsitoAutomatico struct {
	// "Fallimento" | "Successo" | "Colpo critico"
	Esito     string                       `json:"esito"`
	Dettaglio VantaggioSvantaggioDettaglio `json:"dettaglio"`
	// "proprio" (default se assente) | "contro"
	Soggetto        *string        `json:"soggetto,omitempty"`
	DistanzaMassima *common.Misura `json:"distanza-massima,omitempty"`
	Situazione      *string        `json:"situazione,omitempty"`
}

// ModificatoreRestrizione: ciò che la creatura non può fare (es.
// Incapacitato: azioni, azioni bonus, reazioni).
type ModificatoreRestrizione struct {
	// "Azioni" | "Azioni bonus" | "Reazioni" | "Parlare" | "Concentrazione" |
	// "Aumento della velocità" | "Movimento" | "Attaccare" | "Avvicinarsi"
	Restrizioni []string `json:"restrizioni"`
	// Descrizione: verso chi o come vale il divieto, quando non è assoluto
	Descrizione *string `json:"descrizione,omitempty"`
}
