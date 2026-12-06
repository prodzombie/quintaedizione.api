// Package deck serve i mazzi di incantesimi: quali incantesimi un personaggio
// può scegliere, date le sue classi, e il PDF delle carte.
//
// Gli incantesimi sono quelli del catalogo SRD e quelli creati dagli utenti
// (contenuti di tipo "incantesimo" dell'archivio internal/contenuti). Il mazzo
// salvato è a sua volta un contenuto, di tipo "deck".
package deck

const (
	// tipi di contenuto dell'archivio
	TipoIncantesimo = "incantesimo"
	TipoDeck        = "deck"
	// TipoSottoclasse: le sottoclassi degli utenti (internal/classi), di cui
	// un mazzo può prendere gli incantesimi sempre preparati
	TipoSottoclasse = "sottoclasse"
	// TipoClasse: le classi degli utenti, con la loro lista di incantesimi
	TipoClasse = "classe"

	// valori di IncantesimoDisponibile.Origine
	OrigineClasse      = "classe"
	OrigineSottoclasse = "sottoclasse"
	OrigineIncluso     = "incluso"

	// valori di RichiestaDisponibili.ContenutiUtente
	ContenutiPubblici = "pubblici"
	ContenutiMiei     = "miei"

	MaxClassi      = 4
	MaxIncantesimi = 200
)

// ClasseScelta è una classe del personaggio con il suo livello (schema
// ClasseDeck dello swagger).
type ClasseScelta struct {
	IDClasse      string `json:"id-classe"`
	Livello       int    `json:"livello"`
	IDSottoclasse string `json:"id-sotto-classe,omitempty"`
}

// RichiestaDisponibili è il body di POST /incantesimi/disponibili.
type RichiestaDisponibili struct {
	Classi         []ClasseScelta `json:"classi"`
	TuttiILivelli  bool           `json:"tutti-i-livelli"`
	Documentazione []string       `json:"documentazione-di-riferimento"`
	// ContenutiUtente: "pubblici" e/o "miei"; vuoto = solo il catalogo
	ContenutiUtente []string `json:"contenuti-utente"`
	Includi         []string `json:"includi"`
}

// ClasseRiconosciuta è una classe della richiesta con ciò che il catalogo ne
// dice a quel livello.
type ClasseRiconosciuta struct {
	IDClasse string `json:"id-classe"`
	Nome     string `json:"nome"`
	Livello  int    `json:"livello"`
	// LivelloMassimoIncantesimi: nil se a quel livello la classe non ha slot
	LivelloMassimoIncantesimi *int   `json:"livello-massimo-incantesimi,omitempty"`
	Trucchetti                bool   `json:"trucchetti"`
	IDSottoclasse             string `json:"id-sotto-classe,omitempty"`
	NomeSottoclasse           string `json:"nome-sotto-classe,omitempty"`
	// sempreDiSottoclasse: per la sottoclasse di un utente, gli incantesimi
	// sempre preparati fino a quel livello (quelli del catalogo si leggono
	// dal database)
	sempreDiSottoclasse []string
	// per la classe di un utente (lista-incantesimi): le classi del catalogo
	// di cui usa la lista e gli incantesimi che aggiunge
	comeClassi, aggiunti []string
}

// IncantesimoDisponibile è la voce leggera di un incantesimo.
type IncantesimoDisponibile struct {
	ID                        string   `json:"id"`
	Nome                      string   `json:"nome"`
	Livello                   int      `json:"livello"`
	ScuolaDiMagia             string   `json:"scuola-di-magia"`
	Concentrazione            bool     `json:"concentrazione"`
	Rituale                   bool     `json:"rituale"`
	Classi                    []string `json:"classi"`
	DocumentazioneRiferimento string   `json:"documentazione-di-riferimento"`
	Origine                   string   `json:"origine"`
	SemprePreparato           bool     `json:"sempre-preparato,omitempty"`
	// solo per i contenuti degli utenti
	Mio   *bool  `json:"mio,omitempty"`
	Stato string `json:"stato,omitempty"`
}

// Disponibili è la risposta di POST /incantesimi/disponibili.
type Disponibili struct {
	Classi      []ClasseRiconosciuta     `json:"classi"`
	Incantesimi []IncantesimoDisponibile `json:"incantesimi"`
	NonTrovati  []string                 `json:"non-trovati"`
}

// RichiestaCarte è il body di POST /incantesimi/carte.
type RichiestaCarte struct {
	Incantesimi []string `json:"incantesimi"`
}

// Carte è il PDF delle carte con ciò che serve a chi chiama.
type Carte struct {
	PDF []byte
	// Abbreviate: gli id degli incantesimi il cui testo non è entrato per
	// intero né con una sintesi
	Abbreviate []string
}

// DeckSalvato è il documento di un contenuto di tipo deck (schema Deck).
type DeckSalvato struct {
	Descrizione string         `json:"descrizione,omitempty"`
	Classi      []ClasseScelta `json:"classi,omitempty"`
	Incantesimi []string       `json:"incantesimi"`
}

// SlotClasse è ciò che una classe dà a un certo livello.
type SlotClasse struct {
	Nome string
	// LivelloMassimo: il livello più alto che la classe può lanciare (slot, o
	// incantesimi concessi da un privilegio come l'Arcanum mistico); 0 se nessuno
	LivelloMassimo int
	Trucchetti     bool
}

// Sottoclasse è una sottoclasse con la classe a cui appartiene.
type Sottoclasse struct {
	Nome     string
	IDClasse string
}

// IncantesimoCatalogo è la voce leggera di un incantesimo del catalogo, con
// gli id delle classi che lo hanno in lista.
type IncantesimoCatalogo struct {
	ID             string
	Nome           string
	Livello        int
	ScuolaDiMagia  string
	Concentrazione bool
	Rituale        bool
	Documentazione string
	Classi         []string
}
