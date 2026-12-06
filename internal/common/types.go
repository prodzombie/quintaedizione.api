package common

// ============================================================================
// ENUM TYPES — dallo swagger
// ============================================================================

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// Caratteristica enum
type Caratteristica string

const (
	CaratteristicaForza        Caratteristica = "Forza"
	CaratteristicaDestrezza    Caratteristica = "Destrezza"
	CaratteristicaCostituzione Caratteristica = "Costituzione"
	CaratteristicaIntelligenza Caratteristica = "Intelligenza"
	CaratteristicaSaggezza     Caratteristica = "Saggezza"
	CaratteristicaCarisma      Caratteristica = "Carisma"
	CaratteristicaNessuna      Caratteristica = "Nessuna"
	CaratteristicaAutomatica   Caratteristica = "Automatica"
	// CaratteristicaIncantatore indica la caratteristica da incantatore di
	// chi lancia (es. "2d8 più il modificatore di caratteristica da
	// incantatore"); ammessa solo dove lo swagger la dichiara (danni, cure,
	// Formula)
	CaratteristicaIncantatore Caratteristica = "Incantatore"
)

// AllCaratteristica restituisce tutti i valori validi per Caratteristica.
func AllCaratteristica() []Caratteristica {
	return []Caratteristica{
		CaratteristicaForza,
		CaratteristicaDestrezza,
		CaratteristicaCostituzione,
		CaratteristicaIntelligenza,
		CaratteristicaSaggezza,
		CaratteristicaCarisma,
		CaratteristicaNessuna,
		CaratteristicaAutomatica,
		CaratteristicaIncantatore,
	}
}

// IsValid verifica se il valore è un Caratteristica valido.
func (t Caratteristica) Valid() bool {
	for _, v := range AllCaratteristica() {
		if t == v {
			return true
		}
	}
	return false
}

// TipoElemento è il discriminatore usato da Effetto, Azione, Attacco, Cura
// e Incantesimo nel oneOf di AzioneLeggendaria.AzioneLeggendaria.
type TipoElemento string

const (
	TipoElementoAttacco     TipoElemento = "attacco"
	TipoElementoAzione      TipoElemento = "azione"
	TipoElementoEffetto     TipoElemento = "effetto"
	TipoElementoCura        TipoElemento = "cura"
	TipoElementoIncantesimo TipoElemento = "incantesimo"
)

// AllTipoElemento restituisce tutti i valori validi per TipoElemento.
func AllTipoElemento() []TipoElemento {
	return []TipoElemento{
		TipoElementoAttacco,
		TipoElementoAzione,
		TipoElementoEffetto,
		TipoElementoCura,
		TipoElementoIncantesimo,
	}
}

// Valid verifica se il valore è un TipoElemento valido.
func (t TipoElemento) Valid() bool {
	for _, v := range AllTipoElemento() {
		if t == v {
			return true
		}
	}
	return false
}

// Abilita enum
type Abilita string

const (
	AbilitaAcrobazia         Abilita = "Acrobazia"
	AbilitaAddestrareAnimali Abilita = "Addestrare Animali"
	AbilitaArcano            Abilita = "Arcano"
	AbilitaAtletica          Abilita = "Atletica"
	AbilitaPersuasione       Abilita = "Persuasione"
	AbilitaFurtivita         Abilita = "Furtività"
	AbilitaIndagare          Abilita = "Indagare"
	AbilitaInganno           Abilita = "Inganno"
	AbilitaIntimidire        Abilita = "Intimidire"
	AbilitaIntuizione        Abilita = "Intuizione"
	AbilitaMedicina          Abilita = "Medicina"
	AbilitaNatura            Abilita = "Natura"
	AbilitaPercezione        Abilita = "Percezione"
	AbilitaIntrattenere      Abilita = "Intrattenere"
	AbilitaRapidita          Abilita = "Rapidità di mano"
	AbilitaReligione         Abilita = "Religione"
	AbilitaSopravvivenza     Abilita = "Sopravvivenza"
	AbilitaStoria            Abilita = "Storia"
)

// AllAbilita restituisce tutti i valori validi per Abilita.
func AllAbilita() []Abilita {
	return []Abilita{
		AbilitaAcrobazia,
		AbilitaAddestrareAnimali,
		AbilitaArcano,
		AbilitaAtletica,
		AbilitaPersuasione,
		AbilitaFurtivita,
		AbilitaIndagare,
		AbilitaInganno,
		AbilitaIntimidire,
		AbilitaIntuizione,
		AbilitaMedicina,
		AbilitaNatura,
		AbilitaPercezione,
		AbilitaIntrattenere,
		AbilitaRapidita,
		AbilitaReligione,
		AbilitaSopravvivenza,
		AbilitaStoria,
	}
}

// IsValid verifica se il valore è un Abilita valido.
func (t Abilita) Valid() bool {
	for _, v := range AllAbilita() {
		if t == v {
			return true
		}
	}
	return false
}

// Competenza enum — usato in ModificatoreCompetenza*
type Competenza string

const (
	CompetenzaNonCompetenza Competenza = "Non Competenza"
	CompetenzaMezza         Competenza = "Mezza Competenza"
	CompetenzaCompetenza    Competenza = "Competenza"
	CompetenzaExpertise     Competenza = "Expertise"
)

// TipoModifica enum — usato in vari Modificatore
type TipoModifica string

const (
	TipoModificaMinimo         TipoModifica = "minimo"
	TipoModificaMassimo        TipoModifica = "massimo"
	TipoModificaMoltiplicatore TipoModifica = "moltiplicatore"
	TipoModificaSovrascrittura TipoModifica = "sovrascrittura"
	TipoModificaSomma          TipoModifica = "somma"
	TipoModificaAggiunta       TipoModifica = "Aggiunta"
	TipoModificaRimozione      TipoModifica = "Rimozione"
)

// TipoDifesa enum
type TipoDifesa string

const (
	TipoDifesaResistenza    TipoDifesa = "Resistenza"
	TipoDifesaImmunita      TipoDifesa = "Immunità"
	TipoDifesaVulnerabilita TipoDifesa = "Vulnerabilità"
)

// TipoVantaggioSvantaggio enum
type TipoVantaggioSvantaggio string

const (
	TipoVantaggio  TipoVantaggioSvantaggio = "Vantaggio"
	TipoSvantaggio TipoVantaggioSvantaggio = "Svantaggio"
)

// SiApplicaA enum — per VantaggioSvantaggio
type SiApplicaA string

const (
	SiApplicaAProvaAbilita        SiApplicaA = "prova di abilità"
	SiApplicaAProvaCaratteristica SiApplicaA = "prova di caratteristica"
	SiApplicaATiroSalvezza        SiApplicaA = "tiro salvezza"
	SiApplicaATiroPerColpire      SiApplicaA = "tiro per colpire"
	SiApplicaATiroIniziativa      SiApplicaA = "tiro iniziativa"
)

// SiApplicaAEffetto enum — per Effetto.SiApplicaA
type SiApplicaAEffetto string

const (
	EffettoDanno          SiApplicaAEffetto = "Danno"
	EffettoAttacco        SiApplicaAEffetto = "Attacco"
	EffettoTiroSalvezza   SiApplicaAEffetto = "Tiro Salvezza"
	EffettoProvaAbilita   SiApplicaAEffetto = "Prova di Abilità"
	EffettoIniziativa     SiApplicaAEffetto = "Iniziativa"
	EffettoAbilita        SiApplicaAEffetto = "Abilità"
	EffettoCaratteristica SiApplicaAEffetto = "Caratteristica"
	EffettoClasseArmatura SiApplicaAEffetto = "Classe Armatura"
	EffettoCondizione     SiApplicaAEffetto = "Condizione"
)

// TipoVelocita enum
type TipoVelocita string

const (
	VelocitaCorsa       TipoVelocita = "Corsa"
	VelocitaVolo        TipoVelocita = "Volo"
	VelocitaNuoto       TipoVelocita = "Nuoto"
	VelocitaScavo       TipoVelocita = "Scavo"
	VelocitaArrampicata TipoVelocita = "Arrampicata"
)

// TipoTiroPerColpireBersaglio enum
type TipoTiroPerColpireBersaglio string

const (
	BersagliaTutti       TipoTiroPerColpireBersaglio = "Tutti"
	BersagliaMelee       TipoTiroPerColpireBersaglio = "Melee"
	BersagliaDistanza    TipoTiroPerColpireBersaglio = "Distanza"
	BersagliaIncantesimo TipoTiroPerColpireBersaglio = "Incantesimo"
)

// TipoModificatoreGlobaleIncantesimo enum
type TipoModificatoreGlobaleIncantesimo string

const (
	ModGlobTiroPerColpireIncantesimo   TipoModificatoreGlobaleIncantesimo = "Tiro per colpire Incantesimo"
	ModGlobClasseDifficoltaIncantesimo TipoModificatoreGlobaleIncantesimo = "Classe di difficoltà Incantesimo"
)

// ElencoCondizioni enum
type ElencoCondizioni string

const (
	CondizioneAccecato      ElencoCondizioni = "Accecato"
	CondizioneAffascinato   ElencoCondizioni = "Affascinato"
	CondizioneAfferrato     ElencoCondizioni = "Afferrato"
	CondizioneAssordato     ElencoCondizioni = "Assordato"
	CondizioneAvvelenato    ElencoCondizioni = "Avvelenato"
	CondizioneInFiamme      ElencoCondizioni = "In fiamme"
	CondizioneIncapacitato  ElencoCondizioni = "Incapacitato"
	CondizioneIndebolimento ElencoCondizioni = "Indebolimento"
	CondizioneInvisibile    ElencoCondizioni = "Invisibile"
	CondizioneParalizzato   ElencoCondizioni = "Paralizzato"
	CondizionePetrificato   ElencoCondizioni = "Pietrificato"
	CondizionePrivoDiSensi  ElencoCondizioni = "Privo di sensi"
	CondizioneProno         ElencoCondizioni = "Prono"
	CondizioneSorpreso      ElencoCondizioni = "Sorpreso"
	CondizioneSpaventato    ElencoCondizioni = "Spaventato"
	CondizioneStordito      ElencoCondizioni = "Stordito"
	CondizioneTrattenuto    ElencoCondizioni = "Trattenuto"
)

// AllElencoCondizioni restituisce tutti i valori validi per ElencoCondizioni.
func AllElencoCondizioni() []ElencoCondizioni {
	return []ElencoCondizioni{
		CondizioneAccecato,
		CondizioneAffascinato,
		CondizioneAfferrato,
		CondizioneAssordato,
		CondizioneAvvelenato,
		CondizioneInFiamme,
		CondizioneIncapacitato,
		CondizioneIndebolimento,
		CondizioneInvisibile,
		CondizioneParalizzato,
		CondizionePetrificato,
		CondizionePrivoDiSensi,
		CondizioneProno,
		CondizioneSorpreso,
		CondizioneSpaventato,
		CondizioneStordito,
		CondizioneTrattenuto,
	}
}

// IsValid verifica se il valore è un ElencoCondizioni valido.
func (t ElencoCondizioni) Valid() bool {
	for _, v := range AllElencoCondizioni() {
		if t == v {
			return true
		}
	}
	return false
}

func (e *ElencoCondizioni) Scan(src any) error {
	if src == nil {
		*e = ""
		return nil
	}
	switch v := src.(type) {
	case string:
		*e = ElencoCondizioni(v)
	case []byte:
		*e = ElencoCondizioni(v)
	default:
		return fmt.Errorf("ElencoCondizioni: tipo non supportato %T", src)
	}
	return nil
}

// CategoriaDannoCondizione discriminator
type CategoriaDannoCondizione string

const (
	CategoriaDanno      CategoriaDannoCondizione = "Danno"
	CategoriaCondizione CategoriaDannoCondizione = "Condizione"
)

// ElencoTipoDanno enum
type ElencoTipoDanno string

// Valori della tabella "Tipi di danno" dell'SRD italiano ("Freddo" e
// "Tagliente": prima "Ghiaccio" e "Tagliante", che scartavano le difese dei
// mostri scritte con il termine corretto).
const (
	DannoAcido       ElencoTipoDanno = "Acido"
	DannoFuoco       ElencoTipoDanno = "Fuoco"
	DannoFreddo      ElencoTipoDanno = "Freddo"
	DannoFulmine     ElencoTipoDanno = "Fulmine"
	DannoTuono       ElencoTipoDanno = "Tuono"
	DannoVeleno      ElencoTipoDanno = "Veleno"
	DannoNecrotico   ElencoTipoDanno = "Necrotico"
	DannoRadioso     ElencoTipoDanno = "Radioso"
	DannoForza       ElencoTipoDanno = "Forza"
	DannoPsichico    ElencoTipoDanno = "Psichico"
	DannoTagliente   ElencoTipoDanno = "Tagliente"
	DannoPerforante  ElencoTipoDanno = "Perforante"
	DannoContundente ElencoTipoDanno = "Contundente"
)

// AllElencoTipoDanno restituisce tutti i valori validi per TipoDanno.
func AllElencoTipoDanno() []ElencoTipoDanno {
	return []ElencoTipoDanno{
		DannoAcido,
		DannoFuoco,
		DannoFreddo,
		DannoFulmine,
		DannoTuono,
		DannoVeleno,
		DannoNecrotico,
		DannoRadioso,
		DannoForza,
		DannoPsichico,
		DannoTagliente,
		DannoPerforante,
		DannoContundente,
	}
}

// IsValid verifica se il valore è un ElencoTipoDanno valido.
func (t ElencoTipoDanno) Valid() bool {
	for _, v := range AllElencoTipoDanno() {
		if t == v {
			return true
		}
	}
	return false
}

func (e *ElencoTipoDanno) Scan(src any) error {
	if src == nil {
		*e = ""
		return nil
	}
	switch v := src.(type) {
	case string:
		*e = ElencoTipoDanno(v)
	case []byte:
		*e = ElencoTipoDanno(v)
	default:
		return fmt.Errorf("ElencoTipoDanno: tipo non supportato %T", src)
	}
	return nil
}

// TipoDado enum
type TipoDado string

const (
	DadoD3   TipoDado = "d3"
	DadoD4   TipoDado = "d4"
	DadoD6   TipoDado = "d6"
	DadoD8   TipoDado = "d8"
	DadoD10  TipoDado = "d10"
	DadoD12  TipoDado = "d12"
	DadoD20  TipoDado = "d20"
	DadoD100 TipoDado = "d100"
)

// AllTipoDado restituisce tutti i valori validi per TipoDado.
func AllTipoDado() []TipoDado {
	return []TipoDado{
		DadoD3,
		DadoD4,
		DadoD6,
		DadoD8,
		DadoD10,
		DadoD12,
		DadoD20,
		DadoD100,
	}
}

// IsValid verifica se il valore è un TipoDado valido.
func (t TipoDado) Valid() bool {
	for _, v := range AllTipoDado() {
		if t == v {
			return true
		}
	}
	return false
}

// DocumentazioneRiferimento enum
type DocumentazioneRiferimento string

const (
	DocDND2024 DocumentazioneRiferimento = "DND 2024"
)

// AllDocumentazioneRiferimento restituisce tutti i valori validi per DocumentazioneRiferimento.
func AllDocumentazioneRiferimento() []DocumentazioneRiferimento {
	return []DocumentazioneRiferimento{
		DocDND2024,
	}
}

// IsValid verifica se il valore è un DocumentazioneRiferimento valido.
func (t DocumentazioneRiferimento) Valid() bool {
	for _, v := range AllDocumentazioneRiferimento() {
		if t == v {
			return true
		}
	}
	return false
}

// ============================================================================
// TIPI COMUNI — usati in tutto il progetto
// ============================================================================

// Importo rappresenta un valore monetario
type Importo struct {
	Quantita int64  `json:"quantità"`
	Valuta   Valuta `json:"valuta"`
}

// Valuta rappresenta il tipo di moneta
type Valuta struct {
	TipoMoneta        string  `json:"tipo-moneta"`
	ValoreInMoneteOro float64 `json:"valore-in-monete-oro"`
}

// EquipaggiamentoDiPartenza: le opzioni tra cui si sceglie l'equipaggiamento
// iniziale, nella stessa forma per classi e background (esito 81). La C c'è
// solo per le classi con tre opzioni (es. Guerriero).
type EquipaggiamentoDiPartenza struct {
	OpzioneA *OpzioneEquipaggiamento `json:"opzione-a,omitempty"`
	OpzioneB *OpzioneEquipaggiamento `json:"opzione-b,omitempty"`
	OpzioneC *OpzioneEquipaggiamento `json:"opzione-c,omitempty"`
}

// OpzioneEquipaggiamento: gli oggetti dell'opzione e le monete; un'opzione
// di sole monete ha gli oggetti vuoti.
type OpzioneEquipaggiamento struct {
	Oggetti    []OggettoEquipaggiamento `json:"oggetti"`
	Borsellino []Importo                `json:"borsellino"`
}

// OggettoEquipaggiamento: un oggetto del catalogo con la sua quantità.
type OggettoEquipaggiamento struct {
	IDOggetto string `json:"id-oggetto"`
	Quantita  int    `json:"quantita"`
}

// Misura rappresenta una grandezza con unità
type Misura struct {
	Valore        float64 `json:"valore"`
	UnitaDiMisura string  `json:"unità-di-misura"`
}

// Peso rappresenta il peso di un oggetto
type Peso struct {
	Valore        float64 `json:"valore"`
	UnitaDiMisura string  `json:"unità-di-misura"`
}

// Velocita rappresenta una velocità
type Velocita struct {
	Tipo TipoVelocita `json:"tipo"`
	// decimale: velocità come 4,5 m o 10,5 m (con int32 venivano troncate)
	Valore        float64 `json:"valore"`
	UnitaDiMisura string  `json:"unità-di-misura"`
}

// Gittata rappresenta la portata di un attacco/incantesimo
type Gittata struct {
	DistanzaMinima  float64 `json:"distanza-minima"`
	DistanzaMassima float64 `json:"distanza-massima"`
	UnitaDiMisura   string  `json:"unità-di-misura"`
}

// GittataRavvicinata per incantesimi con gittata Tocco/Sé Stessi
type GittataRavvicinata struct {
	Distanza string `json:"distanza"` // "Tocco" | "Sé Stessi"
}

// TipiDiDanno rappresenta un tipo di danno con categoria discriminator
type TipiDiDanno struct {
	Categoria CategoriaDannoCondizione `json:"categoria"`
	TipoDanno ElencoTipoDanno          `json:"tipo-di-danno"`
}

// TipiDiCondizione rappresenta una condizione con categoria discriminator
type TipiDiCondizione struct {
	Categoria  CategoriaDannoCondizione `json:"categoria"`
	Condizione ElencoCondizioni         `json:"tipo-di-condizione"`
}

// Danno rappresenta una componente di danno (schema ElementoDanno). Dadi
// opzionali: un danno fisso senza dadi ("1 danno perforante") ha solo Bonus.
type Danno struct {
	TipoDiDanno  []TipiDiDanno `json:"tipo-di-danno"`
	NumeroDiDadi *int32        `json:"numero-di-dadi,omitempty"`
	TipoDiDado   *TipoDado     `json:"tipo-di-dado,omitempty"`
	// "Nessuna" | "Automatica" | "Incantatore" | Caratteristica
	CaratteristicaAssociata string `json:"caratteristica-associata,omitempty"`
	// Bonus fisso della formula ("2d6 + 5" → 5); assente se non c'è
	Bonus *int32 `json:"bonus,omitempty"`
	// Scalatura: numero di dadi raggiunto ai livelli del personaggio
	// indicati (es. Soffio del dragonide 1d10 → 2d10 al 5º livello)
	Scalatura []ScalaturaLivello `json:"scalatura,omitempty"`
}

// ScalaturaLivello è il valore (dadi e/o fisso) in vigore a partire da un
// livello.
type ScalaturaLivello struct {
	Livello      int32     `json:"livello"`
	NumeroDiDadi *int32    `json:"numero-di-dadi,omitempty"`
	TipoDiDado   *TipoDado `json:"tipo-di-dado,omitempty"`
	ValoreFisso  *int32    `json:"valore-fisso,omitempty"`
}

// Formula è un valore calcolato: dadi + valore fisso + modificatore di
// caratteristica (o da incantatore) + bonus di competenza + livello ×
// moltiplicatore, con minimo/massimo e scalatura per livello. Tutti i campi
// sono opzionali e si sommano.
type Formula struct {
	NumeroDiDadi          *int32             `json:"numero-di-dadi,omitempty"`
	TipoDiDado            *TipoDado          `json:"tipo-di-dado,omitempty"`
	ValoreFisso           *int32             `json:"valore-fisso,omitempty"`
	Caratteristica        *Caratteristica    `json:"caratteristica,omitempty"` // Caratteristica | "Incantatore"
	BonusCompetenza       *bool              `json:"bonus-competenza,omitempty"`
	MoltiplicatoreLivello *float64           `json:"moltiplicatore-livello,omitempty"`
	LivelloRiferimento    *string            `json:"livello-riferimento,omitempty"` // "personaggio" | "classe"
	Minimo                *int32             `json:"minimo,omitempty"`
	Massimo               *int32             `json:"massimo,omitempty"`
	Scalatura             []ScalaturaLivello `json:"scalatura,omitempty"`
	Descrizione           *string            `json:"descrizione,omitempty"`
	// ValoreDiClasse: il nome di una colonna della tabella della classe
	// (es. "Dado di Arti Marziali"): un intero si somma, un dado dà i dadi
	ValoreDiClasse *string `json:"valore-di-classe,omitempty"`
}

// Bersaglio è chi riceve un effetto, una cura, un'azione o un attacco
// (swagger Bersaglio). Assente = chi possiede l'effetto.
type Bersaglio struct {
	// "Sé stesso" | "Creatura" | "Alleato" | "Nemico" | "Oggetto" | "Punto" | "Area"
	Tipo           string   `json:"tipo"`
	Numero         *int32   `json:"numero,omitempty"`
	NumeroFormula  *Formula `json:"numero-formula,omitempty"`
	Gittata        *Misura  `json:"gittata,omitempty"`
	Visibile       *bool    `json:"visibile,omitempty"`
	SeIncluso      *bool    `json:"sé-incluso,omitempty"`
	FormaArea      *string  `json:"forma-area,omitempty"`
	DimensioneArea *Misura  `json:"dimensione-area,omitempty"`
	Descrizione    *string  `json:"descrizione,omitempty"`
}

// InnescoEffetto è l'evento che attiva un effetto (swagger InnescoEffetto).
type InnescoEffetto struct {
	Evento            string  `json:"evento"`
	Soggetto          *string `json:"soggetto,omitempty"`
	SogliaPuntiFerita *int32  `json:"soglia-punti-ferita,omitempty"`
	SogliaPercentuale *int32  `json:"soglia-percentuale,omitempty"`
	// "Pari o sotto" (default) | "Sopra"
	Verso            *string `json:"verso,omitempty"`
	EffettoSorgente  *string `json:"effetto-sorgente,omitempty"`
	UnaVoltaPerTurno *bool   `json:"una-volta-per-turno,omitempty"`
	Descrizione      *string `json:"descrizione,omitempty"`
}

// Durata è la durata di un effetto.
type Durata struct {
	// "Istantanea" | "Round" | "Minuti" | "Ore" | "Giorni" |
	// "Fino all'inizio del turno successivo" | "Fino alla fine del turno
	// successivo" | "Fino alla fine del turno" | "Fino a dissolto" | "Speciale"
	Tipo           string  `json:"tipo"`
	Valore         *int32  `json:"valore,omitempty"`
	TurnoDi        *string `json:"turno-di,omitempty"` // "sorgente" | "bersaglio"
	Concentrazione *bool   `json:"concentrazione,omitempty"`
	Descrizione    *string `json:"descrizione,omitempty"`
}

// ConsumoRisorsa collega attacco, azione, effetto o cura alla Risorsa del
// proprietario che consumano. Almeno uno tra IDRisorsa e NomeRisorsa: i
// privilegi di classe si collegano per nome alle risorse-di-classe, che
// hanno una riga (e un id) per livello.
type ConsumoRisorsa struct {
	IDRisorsa   string  `json:"id-risorsa,omitempty"`
	NomeRisorsa *string `json:"nome-risorsa,omitempty"`
	Quantita    *int32  `json:"quantità,omitempty"`
}

// RipetizioneTiroSalvezza: il bersaglio ripete il tiro salvezza per
// terminare l'effetto.
type RipetizioneTiroSalvezza struct {
	// "Fine turno bersaglio" | "Inizio turno bersaglio" | "Quando subisce
	// danni" | "Con un'azione" | "Altro"
	Momento     string  `json:"momento"`
	Descrizione *string `json:"descrizione,omitempty"`
}

// MovimentoForzato è uno spostamento imposto al bersaglio.
type MovimentoForzato struct {
	Tipo     string  `json:"tipo"` // "Spinta" | "Trascinamento"
	Distanza *Misura `json:"distanza,omitempty"`
	// "Lontano dalla sorgente" | "Verso la sorgente" | "Libero"
	Verso       *string `json:"verso,omitempty"`
	Descrizione *string `json:"descrizione,omitempty"`
}

// ValoreSituazionale è un valore valido in una situazione specifica.
type ValoreSituazionale struct {
	Valore     int32  `json:"valore"`
	Situazione string `json:"situazione"`
}

// RicaricaRisorsa: ricarica dei mostri, la risorsa torna disponibile se il
// tiro all'inizio del turno è >= ValoreMinimo (es. "Ricarica 5–6" → d6, 5).
type RicaricaRisorsa struct {
	TipoDiDado   *TipoDado `json:"tipo-di-dado,omitempty"`
	ValoreMinimo int32     `json:"valore-minimo"`
}

// Risorsa rappresenta una risorsa con carica e reset
type Risorsa struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
	// Privilegio: per le risorse della tabella di una classe o sottoclasse,
	// il nome del privilegio a cui appartengono (6/12/2026)
	Privilegio    *string `json:"privilegio,omitempty"`
	ValoreAttuale int32  `json:"valore-attuale"`
	ValoreMassimo int32  `json:"valore-massimo"`
	// NumeroDadi/TipoDado: per risorse il cui valore è espresso come dado
	// che scala per livello (es. Attacco Furtivo "1d6"→"10d6", Dado di
	// Arti Marziali "1d6"→"1d12") invece di un intero puro — ValoreAttuale/
	// ValoreMassimo riportano comunque il numero di dadi per compatibilità
	// con i consumatori che leggono solo quei campi.
	NumeroDadi          *int32    `json:"numero-dadi,omitempty"`
	TipoDado            *TipoDado `json:"tipo-dado,omitempty"`
	ResetConRiposoBreve bool      `json:"reset-con-riposo-breve"`
	ResetConRiposoLungo bool      `json:"reset-con-riposo-lungo"`
	ResetAlba           bool      `json:"reset-alba"`
	ResetInizioTurno    bool      `json:"reset-inizio-turno,omitempty"`
	// ValoreMassimoSituazionale: massimi alternativi in situazioni
	// specifiche (es. 4/giorno "nella tana")
	ValoreMassimoSituazionale []ValoreSituazionale `json:"valore-massimo-situazionale,omitempty"`
	ProprietaRecupero         *ProprietaRecupero   `json:"proprietà-recupero,omitempty"`
	// ProprietaRecuperoRiposoBreve: recupero con un riposo breve quando è
	// diverso dagli altri reset (es. Ira: 1 al riposo breve, tutte al lungo)
	ProprietaRecuperoRiposoBreve *ProprietaRecupero `json:"proprietà-recupero-riposo-breve,omitempty"`
	// FormulaValoreMassimo: massimo calcolato (es. pari al bonus di
	// competenza); ValoreMassimo riporta comunque il valore quando è noto
	FormulaValoreMassimo *Formula         `json:"formula-valore-massimo,omitempty"`
	Ricarica             *RicaricaRisorsa `json:"ricarica,omitempty"`
}

// ProprietaRecupero descrive come si recupera una risorsa
// oneOf: TiroDiDado | ValoreFisso — gestiamo con campo discriminante
type ProprietaRecupero struct {
	// "Tiro di Dado" | "Fisso" | "Pieno" | "Metà" (enum TipoRecuperoRisorsa)
	TipoRecupero string `json:"tipo-recupero"`
	// Per Tiro di Dado (nomi come negli schemi TiroDiDado/ElementoDanno
	// dello swagger: prima "numero-dadi"/"tipo-dado", mai popolati)
	NumeroDadi *int32    `json:"numero-di-dadi,omitempty"`
	TipoDado   *TipoDado `json:"tipo-di-dado,omitempty"`
	Bonus      *int32    `json:"bonus,omitempty"`
	// Per Fisso
	Valore *int32 `json:"valore,omitempty"`
}

// LinkEffetto rappresenta il link di un Effetto a un'altra entità
// oneOf tra vari tipi di link
type LinkEffetto struct {
	IDIncantesimo       *string `json:"id-incantesimo,omitempty"`
	IDOggetto           *string `json:"id-oggetto,omitempty"`
	IDCondizione        *string `json:"id-condizione,omitempty"`
	IDMaestria          *string `json:"id-maestria,omitempty"`
	IDAttacco           *string `json:"id-attacco,omitempty"`
	IDTratto            *string `json:"id-tratto,omitempty"`
	IDTiroSalvezza      *string `json:"id-tiro-salvezza,omitempty"`
	IDAzioneLeggendaria *string `json:"id-azione-leggendaria,omitempty"`
}

// AbilitaStruct rappresenta l'oggetto Abilità
type AbilitaStruct struct {
	AbilitaID  Abilita `json:"abilità"`
	Competenza bool    `json:"competenza"`
	Expertise  bool    `json:"expertise"`
	// omitempty: lo swagger dichiara bonus come intero non nullable, quindi
	// un bonus assente va omesso, non emesso come null
	Bonus                   *int32          `json:"bonus,omitempty"`
	CaratteristicaCollegata *Caratteristica `json:"caratteristica-collegata,omitempty"`
}

// StringSliceJSONB è un wrapper generico per []string JSONB
type StringSliceJSONB []string

func (s StringSliceJSONB) Value() (driver.Value, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(s)
}

func (s *StringSliceJSONB) Scan(value interface{}) error {
	if value == nil {
		*s = StringSliceJSONB{}
		return nil
	}
	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("StringSliceJSONB.Scan: tipo non supportato %T", value)
	}
	return json.Unmarshal(data, s)
}
