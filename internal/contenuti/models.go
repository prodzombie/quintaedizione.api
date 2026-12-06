// Package contenuti è l'archivio dei contenuti creati dagli utenti (incontri
// salvati, e in seguito deck, creazioni e schede). È separato dai contenuti
// dell'SRD: un contenuto è un documento JSON nello schema del suo tipo, con un
// proprietario e uno stato di pubblicazione.
//
// Ciclo di vita: privato → in attesa → pubblico oppure rifiutato. Un
// contenuto nasce privato; il proprietario ne chiede la pubblicazione, un
// amministratore la approva o la rifiuta. Modificare un contenuto pubblico,
// in attesa o rifiutato lo riporta a privato: ciò che è pubblico è sempre ciò
// che è stato approvato.
package contenuti

import (
	"context"
	"encoding/json"
	"time"
)

const (
	StatoPrivato   = "privato"
	StatoInAttesa  = "in attesa"
	StatoPubblico  = "pubblico"
	StatoRifiutato = "rifiutato"

	// valore di documentazione-di-riferimento dei contenuti degli utenti
	// (quelli dell'SRD hanno "DND 2024")
	DocumentazioneRiferimento = "Contenuto utente"

	AmbitoMiei     = "miei"
	AmbitoPubblici = "pubblici"
	AmbitoTutti    = "tutti"
	AmbitoInAttesa = "in-attesa"

	EsitoApprovato = "approvato"
	EsitoRifiutato = "rifiutato"

	MaxNome = 200
	MaxNota = 1000
	// tetto ai contenuti di un proprietario: protegge l'archivio
	MaxContenutiPerProprietario = 500
)

// Chiamante è chi sta facendo la richiesta (dai claims del token).
type Chiamante struct {
	OwnerType string
	OwnerID   string
	Admin     bool
}

type chiaveChiamante struct{}

// ConChiamante mette nel contesto chi sta facendo la richiesta: serve ai
// controlli e ai calcoli che devono sapere quali contenuti può vedere (es. i
// mostri degli utenti in un incontro).
func ConChiamante(ctx context.Context, chi Chiamante) context.Context {
	return context.WithValue(ctx, chiaveChiamante{}, chi)
}

// ChiamanteDa restituisce chi sta facendo la richiesta, se il contesto lo dice.
func ChiamanteDa(ctx context.Context) (Chiamante, bool) {
	chi, ok := ctx.Value(chiaveChiamante{}).(Chiamante)
	return chi, ok
}

// Contenuto è un contenuto creato da un utente.
type Contenuto struct {
	ID    string `json:"id"`
	Tipo  string `json:"tipo"`
	Nome  string `json:"nome"`
	Stato string `json:"stato"`
	// Mio: true se il contenuto è di chi chiama
	Mio                       bool            `json:"mio"`
	DocumentazioneRiferimento string          `json:"documentazione-di-riferimento"`
	Dati                      json.RawMessage `json:"dati"`
	// NotaRevisione: visibile solo al proprietario e agli amministratori
	NotaRevisione *string    `json:"nota-revisione,omitempty"`
	CreatoIl      time.Time  `json:"creato-il"`
	AggiornatoIl  time.Time  `json:"aggiornato-il"`
	RichiestoIl   *time.Time `json:"richiesto-il,omitempty"`
	DecisoIl      *time.Time `json:"deciso-il,omitempty"`

	OwnerType string `json:"-"`
	OwnerID   string `json:"-"`
}

// NuovoContenuto è il body di POST /contenuti.
type NuovoContenuto struct {
	Tipo string          `json:"tipo"`
	Nome string          `json:"nome"`
	Dati json.RawMessage `json:"dati"`
}

// ModificaContenuto è il body di PUT /contenuti/{id}: almeno uno dei due.
type ModificaContenuto struct {
	Nome *string         `json:"nome"`
	Dati json.RawMessage `json:"dati"`
}

// Decisione è il body di POST /contenuti/{id}/decisione.
type Decisione struct {
	Esito string `json:"esito"`
	Nota  string `json:"nota"`
}

// Filtri sono i filtri di GET /contenuti.
type Filtri struct {
	Tipo   string
	Ambito string
	Nome   string
	// ClasseAssociata: solo i contenuti con quell'id in dati.id-classe-associata
	ClasseAssociata string
	// Ruolo: solo i personaggi con quel ruolo (giocatore anche quando manca)
	Ruolo  string
	Limit  int
	Offset int
}

// Elenco è la risposta di GET /contenuti.
type Elenco struct {
	NumeroDiElementi int         `json:"numero-di-elementi"`
	Contenuti        []Contenuto `json:"contenuti"`
}
