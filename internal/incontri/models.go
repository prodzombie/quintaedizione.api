// Package incontri calcola la difficoltà di un combattimento secondo la
// sezione "Difficoltà dei combattimenti" dell'SRD: il budget di PE di un
// gruppo (tabella "Budget di PE per personaggio") e i PE dei mostri scelti.
package incontri

// Difficoltà di un combattimento, nell'ordine della tabella dell'SRD.
const (
	DifficoltaFacile    = "Facile"
	DifficoltaMedia     = "Media"
	DifficoltaDifficile = "Difficile"
	// PE dei mostri superiori al budget di un combattimento difficile. Non è
	// una difficoltà della tabella dell'SRD 2024 (che ne ha tre): è il nome
	// scelto per ciò che supera il budget più alto.
	DifficoltaMortale = "Mortale"
)

const (
	LivelloMinimo  = 1
	LivelloMassimo = 20
	// tetto al numero di personaggi e di mostri per richiesta: protegge il
	// calcolo, non è una regola di gioco
	MaxPersonaggi = 50
	MaxMostri     = 100
	MaxQuantita   = 1000
)

// BudgetLivello è una riga della tabella "Budget di PE per personaggio".
type BudgetLivello struct {
	Livello   int `json:"livello"`
	Facile    int `json:"facile"`
	Media     int `json:"media"`
	Difficile int `json:"difficile"`
}

// RispostaBudget è la risposta di GET /incontri/budget-pe.
type RispostaBudget struct {
	BudgetPE []BudgetLivello `json:"budget-pe"`
}

// MostroRichiesto è un mostro (con quantità) di cui calcolare i PE.
type MostroRichiesto struct {
	IDMostro string `json:"id-mostro"`
	Quantita int    `json:"quantità"`
	// NellaTana: usa i PE "nella tana" del mostro, se li ha
	NellaTana bool `json:"nella-tana,omitempty"`
}

// RichiestaCalcolo è il body di POST /incontri/calcolo.
type RichiestaCalcolo struct {
	// Livelli: il livello di ogni personaggio del gruppo
	Livelli []int             `json:"livelli"`
	Mostri  []MostroRichiesto `json:"mostri,omitempty"`
	// OmettiNonTrovati: i mostri che non esistono (o non sono visibili) si
	// tolgono dal calcolo e si elencano in MostriNonTrovati, invece di
	// rendere la richiesta un errore. Serve a riaprire un incontro salvato
	// dopo una ricarica del catalogo che ha tolto un mostro.
	OmettiNonTrovati bool `json:"ometti-non-trovati,omitempty"`
}

// Budget è un valore in PE per ognuna delle tre difficoltà.
type Budget struct {
	Facile    int `json:"facile"`
	Media     int `json:"media"`
	Difficile int `json:"difficile"`
}

// MostroCalcolato è un mostro della richiesta con i suoi PE.
type MostroCalcolato struct {
	IDMostro   string  `json:"id-mostro"`
	Nome       string  `json:"nome"`
	GradoSfida float64 `json:"grado-sfida"`
	Quantita   int     `json:"quantità"`
	NellaTana  bool    `json:"nella-tana,omitempty"`
	PE         int     `json:"pe"`
	PETotali   int     `json:"pe-totali"`
}

// RispostaCalcolo è la risposta di POST /incontri/calcolo.
type RispostaCalcolo struct {
	NumeroPersonaggi int   `json:"numero-personaggi"`
	Livelli          []int `json:"livelli"`
	// Budget del gruppo: somma dei budget di ogni personaggio al suo livello
	Budget   Budget `json:"budget"`
	PETotali int    `json:"pe-totali"`
	// Difficolta: la più bassa il cui budget copre i PE dei mostri; assente
	// se la richiesta non ha mostri
	Difficolta *string `json:"difficoltà,omitempty"`
	// Residuo: budget meno PE dei mostri (negativo se il budget è superato)
	Residuo Budget            `json:"residuo"`
	Mostri  []MostroCalcolato `json:"mostri"`
	// MostriNonTrovati: con OmettiNonTrovati, gli id tolti dal calcolo
	MostriNonTrovati []string `json:"mostri-non-trovati,omitempty"`
}

// MostroElenco è una voce dell'elenco leggero di GET /incontri/mostri.
type MostroElenco struct {
	ID           string   `json:"id"`
	Nome         string   `json:"nome"`
	Taglia       string   `json:"taglia,omitempty"`
	TipoCreatura string   `json:"tipo-creatura,omitempty"`
	GradoSfida   *float64 `json:"grado-sfida"`
	// PE: punti esperienza base; assente per le creature senza punti esperienza
	PE *int `json:"pe,omitempty"`
	// PENellaTana: punti esperienza nella tana, se diversi
	PENellaTana *int `json:"pe-nella-tana,omitempty"`
	// habitat: gli id degli habitat (solo per il filtro, non nella risposta)
	habitat []string
}

// RispostaElencoMostri è la risposta di GET /incontri/mostri.
type RispostaElencoMostri struct {
	NumeroDiElementi int            `json:"numero-di-elementi"`
	Mostri           []MostroElenco `json:"mostri"`
}

// FiltriMostri sono i filtri di GET /incontri/mostri.
type FiltriMostri struct {
	Nome         string
	TipoCreatura string
	// Habitat: id di un habitat (per il catalogo dalla tabella mostri_habitat)
	Habitat    string
	Taglia     string
	GradoSfida *float64
	// PEMassimo: solo i mostri con punti esperienza base entro questo valore
	PEMassimo *int
	// Fonte: FonteCatalogo (default), FonteUtenti o FonteTutti
	Fonte  string
	Limit  int
	Offset int
}

// MostroPE sono i dati di un mostro che servono al calcolo.
type MostroPE struct {
	ID         string
	Nome       string
	GradoSfida float64
	// PE: punti esperienza base; nil se il mostro non ne ha (creature evocate)
	PE *int
	// PETana: punti esperienza "nella tana", se diversi
	PETana *int
}
