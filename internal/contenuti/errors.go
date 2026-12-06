package contenuti

import (
	"errors"
	"fmt"
)

// ErrRichiesta: dati della richiesta non validi (HTTP 400).
type ErrRichiesta struct{ Messaggio string }

func (e *ErrRichiesta) Error() string { return e.Messaggio }

func errRichiesta(formato string, argomenti ...interface{}) error {
	return &ErrRichiesta{Messaggio: fmt.Sprintf(formato, argomenti...)}
}

// ErrStato: lo stato del contenuto non consente l'operazione (HTTP 409).
type ErrStato struct{ Messaggio string }

func (e *ErrStato) Error() string { return e.Messaggio }

var (
	// ErrNonTrovato: il contenuto non esiste o non è visibile a chi chiama.
	// Le due cose non si distinguono, per non rivelare l'esistenza dei
	// contenuti privati degli altri (HTTP 404).
	ErrNonTrovato = errors.New("contenuto non trovato")
	// ErrVietato: l'operazione richiede un permesso che chi chiama non ha
	// (HTTP 403).
	ErrVietato = errors.New("operazione non consentita")
)
