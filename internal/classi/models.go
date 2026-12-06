package classi

import (
	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/common/effetti"
	"quintaedizione.api/internal/common/tratto"
)

// Classe rappresenta lo schema Classe dello swagger
type Classe struct {
	ID                        string                   `json:"id"`
	Nome                      string                   `json:"nome"`
	Descrizione               *string                  `json:"descrizione,omitempty"`
	DocumentazioneRiferimento string                   `json:"documentazione-di-riferimento"`
	DadoVita                  string                   `json:"dado-vita"`
	CaratteristichePrimarie   *CaratteristichePrimarie `json:"caratteristiche-primarie,omitempty"`
	Competenze                *CompetenzeClasse        `json:"competenze,omitempty"`
	// CaratteristicaIncantatore: con quale caratteristica la classe lancia
	// incantesimi; ProgressioneIncantesimi: come i suoi livelli contano per
	// gli slot di un personaggio multiclasse ("completa", "metà", "patto")
	CaratteristicaIncantatore *string                           `json:"caratteristica-da-incantatore,omitempty"`
	// CaratteristicheIncantatore: le caratteristiche tra cui il personaggio
	// sceglie quella da incantatore (almeno due); PuntiFerita: quelli della
	// classe, se non sono quelli del dado vita (6/12/2026)
	CaratteristicheIncantatore []common.Caratteristica `json:"caratteristiche-da-incantatore,omitempty"`
	PuntiFerita                *PuntiFeritaClasse      `json:"punti-ferita,omitempty"`
	ProgressioneIncantesimi   *string                           `json:"progressione-incantesimi,omitempty"`
	Multiclasse               *MulticlasseClasse                `json:"multiclasse,omitempty"`
	ElencoSottoclassi         []SottoclasseRef                  `json:"elenco-sottoclassi"`
	EquipaggiamentoDiPartenza *common.EquipaggiamentoDiPartenza `json:"equipaggiamento-di-partenza,omitempty"`
	ProprietaDiClasse         []ProprietaLivello                `json:"proprietà-di-classe"`
	// ListaIncantesimi: solo per le classi degli utenti; quelle del catalogo
	// hanno la lista sugli incantesimi (Incantesimo.classi)
	ListaIncantesimi *ListaIncantesimi `json:"lista-incantesimi,omitempty"`
	// OpzioniDiClasse: le opzioni che la classe fa scegliere al personaggio
	// (Metamagia dello stregone, Suppliche occulte del warlock)
	OpzioniDiClasse []GruppoOpzioniClasse `json:"opzioni-di-classe,omitempty"`
}

// GruppoOpzioniClasse è un elenco di opzioni tra cui il personaggio sceglie,
// dato da un privilegio della classe, con quante ne spettano per livello.
type GruppoOpzioniClasse struct {
	ID string `json:"id,omitempty"`
	// Nome: il titolo della sezione nel PDF ("Opzioni di metamagia")
	Nome string `json:"nome"`
	// Privilegio: il nome del privilegio della classe che dà le opzioni
	Privilegio string `json:"privilegio,omitempty"`
	// NumeroPerLivello: dal livello indicato spettano Numero opzioni in
	// tutto, fino alla voce successiva; FormulaNumero, se c'è, le calcola
	// (es. pari al bonus di competenza) e vale al posto di NumeroPerLivello
	NumeroPerLivello []NumeroPerLivello `json:"numero-per-livello,omitempty"`
	FormulaNumero    *common.Formula    `json:"formula-numero,omitempty"`
	// Sostituzione: quando e quante opzioni scelte si possono cambiare
	Sostituzione *SostituzioneOpzioni `json:"sostituzione,omitempty"`
	Opzioni      []OpzioneDiClasse    `json:"opzioni"`
}

// SostituzioneOpzioni: "Riposo breve", "Riposo lungo" o "Nuovo livello";
// Quante assente = tutte.
type SostituzioneOpzioni struct {
	Quando string `json:"quando"`
	Quante *int   `json:"quante,omitempty"`
}

type NumeroPerLivello struct {
	Livello int `json:"livello"`
	Numero  int `json:"numero"`
}

// OpzioneDiClasse è un'opzione di Metamagia, una supplica occulta e simili.
type OpzioneDiClasse struct {
	ID          string `json:"id,omitempty"`
	Nome        string `json:"nome"`
	Descrizione string `json:"descrizione,omitempty"`
	// Prerequisito: il testo; LivelloMinimo e IDOpzioniRichieste sono le parti
	// che si leggono in modo strutturato (livello della classe, altre opzioni
	// dello stesso gruppo)
	Prerequisito       *string                `json:"prerequisito,omitempty"`
	LivelloMinimo      *int                   `json:"livello-minimo,omitempty"`
	IDOpzioniRichieste []string               `json:"id-opzioni-richieste,omitempty"`
	Ripetibile         bool                   `json:"ripetibile,omitempty"`
	ConsumoRisorsa     *common.ConsumoRisorsa `json:"consumo-risorsa,omitempty"`
	// TipoAzione, Sintesi e Benefici: un'opzione scelta diventa un privilegio
	// del personaggio, con le stesse parti strutturate di un tratto
	TipoAzione *tratto.TipoAzione `json:"tipo-azione,omitempty"`
	Sintesi    *string            `json:"sintesi,omitempty"`
	tratto.Benefici
}

// ListaIncantesimi: gli incantesimi di una classe creata da un utente, come
// quelli di altre classi del catalogo più un elenco di aggiunte.
type ListaIncantesimi struct {
	ComeClassi  []string `json:"come-classi,omitempty"`
	Incantesimi []string `json:"incantesimi,omitempty"`
}

// CaratteristichePrimarie (schema CaratteristichePrimarie): Combinazione
// vale "tutte" (Destrezza e Saggezza) o "una" (Forza o Destrezza).
type CaratteristichePrimarie struct {
	Elenco       []common.Caratteristica `json:"elenco"`
	Combinazione string                  `json:"combinazione"`
}

// CompetenzeClasse (schema CompetenzeClasse): armi/armature/strumenti
// restano il testo originale, troppo vario per una struttura affidabile.
type CompetenzeClasse struct {
	TiriSalvezza []common.Caratteristica `json:"tiri-salvezza"`
	Abilita      *CompetenzeAbilita      `json:"abilità,omitempty"`
	Armi         *string                 `json:"armi,omitempty"`
	Armature     *string                 `json:"armature,omitempty"`
	// Gli elenchi letti dalle due frasi: categorie di armatura ("Leggera",
	// "Media", "Pesante", "Scudo"), categorie d'arma ("Semplice",
	// "Marziale") e, se le armi da guerra sono limitate, le proprietà che
	// devono avere. Un elenco vuoto è diverso da un elenco assente.
	CategorieArmature     *[]string `json:"categorie-armature,omitempty"`
	CategorieArmi         *[]string `json:"categorie-armi,omitempty"`
	ProprietaArmiDaGuerra []string  `json:"proprietà-armi-da-guerra,omitempty"`
	Strumenti             *string   `json:"strumenti,omitempty"`
}

// CompetenzeAbilita: Opzioni vuoto significa scelta libera tra tutte.
type CompetenzeAbilita struct {
	NumeroScelte int              `json:"numero-scelte"`
	Opzioni      []common.Abilita `json:"opzioni"`
	Descrizione  string           `json:"descrizione"`
}

// MulticlasseClasse: ciò che si ottiene prendendo la classe come seconda
// classe, oltre al dado vita e ai privilegi di 1º livello (SRD, "Come
// personaggio multiclasse").
type MulticlasseClasse struct {
	Testo string `json:"testo"`
	// Armature: le categorie di armatura (Leggera, Media, Pesante, Scudo)
	Armature     []string            `json:"armature"`
	ArmiDaGuerra bool                `json:"armi-da-guerra"`
	Abilita      *MulticlasseAbilita `json:"abilità,omitempty"`
	Strumenti    *string             `json:"strumenti,omitempty"`
}

type MulticlasseAbilita struct {
	NumeroScelte int `json:"numero-scelte"`
	// DallaListaDellaClasse: false se l'abilità si sceglie tra tutte
	DallaListaDellaClasse bool `json:"dalla-lista-della-classe"`
}

// SottoclasseRef è il riferimento a una sottoclasse
type SottoclasseRef struct {
	IDSottoclasse string `json:"id-sottoclasse"`
}

// ProprietaLivello raggruppa tutto ciò che appartiene a un livello di classe
// (riusata anche per SottoClasse.proprietà-di-sottoclasse, stesso schema più
// IncantesimiDiSottoclasse che le classi non popolano mai)
type ProprietaLivello struct {
	LivelloClasse int `json:"livello-classe"`
	// BonusCompetenza: solo nei livelli di una classe; una sottoclasse non ne
	// ha uno proprio, vale quello del livello della classe a cui appartiene
	BonusCompetenza          *int                           `json:"bonus-competenza,omitempty"`
	TrattoDiClasse           []tratto.Tratto                `json:"tratti-di-classe"`
	RisorseDiClasse          []common.Risorsa               `json:"risorse-di-classe,omitempty"`
	ValoriDiClasse           []ValoreDiClasse               `json:"valori-di-classe,omitempty"`
	ModificatoriVelocita     []effetti.ModificatoreVelocita `json:"modificatori-velocita,omitempty"`
	IncantesimiDiClasse      *IncantesimiClasse             `json:"incantesimi-di-classe,omitempty"`
	IncantesimiDiSottoclasse []IncantesimoRef               `json:"incantesimi-di-sottoclasse,omitempty"`
}

// ValoreDiClasse è il valore di una colonna della tabella della classe a un
// livello (schema ValoreDiClasse, esito 78): un intero (Danni dell'Ira 2)
// oppure un dado (Dado di Arti Marziali 1d8). A differenza di una Risorsa non
// si spende e non si ricarica.
type ValoreDiClasse struct {
	ID         string           `json:"id,omitempty"`
	Nome       string           `json:"nome"`
	Valore     *int32           `json:"valore,omitempty"`
	NumeroDadi *int32           `json:"numero-dadi,omitempty"`
	TipoDado   *common.TipoDado `json:"tipo-dado,omitempty"`
	// Privilegio: il privilegio a cui la colonna appartiene (6/12/2026)
	Privilegio *string `json:"privilegio,omitempty"`
}

// PuntiFeritaClasse: i punti ferita della classe senza Costituzione, al 1º
// livello del personaggio e per ogni livello dopo (con i punti ferita fissi);
// assenti, il massimo del dado vita e la sua media per eccesso.
type PuntiFeritaClasse struct {
	PrimoLivello *int `json:"primo-livello,omitempty"`
	PerLivello   *int `json:"per-livello,omitempty"`
}

// IncantesimiClasse descrive slot, incantesimi preparati e trucchetti
// conosciuti per livello
type IncantesimiClasse struct {
	SlotIncantesimi      []SlotIncantesimo `json:"slot-incantesimi,omitempty"`
	IncantesimiPreparati *int              `json:"incantesimi-preparati,omitempty"`
	TrucchettiConosciuti *int              `json:"trucchetti-conosciuti,omitempty"`
	// LivelloMassimoIncantesimi: solo quando un privilegio concede incantesimi
	// di livello più alto degli slot (Arcanum mistico del Warlock)
	LivelloMassimoIncantesimi *int `json:"livello-massimo-incantesimi,omitempty"`
}

// SlotIncantesimo descrive il numero di slot per livello di slot
type SlotIncantesimo struct {
	NumeroSlot             int `json:"numero-slot"`
	LivelloSlotIncantesimo int `json:"livello-slot-incantesimo"`
}

// SottoClasse rappresenta lo schema SottoClasse dello swagger
type SottoClasse struct {
	ID                        string             `json:"id"`
	Nome                      string             `json:"nome"`
	Descrizione               *string            `json:"descrizione,omitempty"`
	DocumentazioneRiferimento string             `json:"documentazione-di-riferimento"`
	IDClasseAssociata         string             `json:"id-classe-associata"`
	ProprietaDiSottoclasse    []ProprietaLivello `json:"proprietà-di-sottoclasse"`
	// OpzioniDiSottoclasse: le opzioni che la sottoclasse fa scegliere, nella
	// forma delle opzioni di classe (es. le ricette di un privilegio)
	OpzioniDiSottoclasse []GruppoOpzioniClasse `json:"opzioni-di-sottoclasse,omitempty"`
}

// IncantesimoRef è il riferimento a un incantesimo della sottoclasse
type IncantesimoRef struct {
	IDIncantesimo string `json:"id-incantesimo"`
	// DalLivello: il livello di classe da cui l'incantesimo è sempre
	// preparato (la tabella del privilegio: 3, 5, 7, 9...); senza, vale dal
	// livello del privilegio
	DalLivello *int32 `json:"dal-livello,omitempty"`
}
