package incontri

import (
	"errors"
	"fmt"
)

// ErrRichiesta è un errore dovuto ai dati della richiesta (HTTP 400).
type ErrRichiesta struct{ Messaggio string }

func (e *ErrRichiesta) Error() string { return e.Messaggio }

func errRichiesta(formato string, argomenti ...interface{}) error {
	return &ErrRichiesta{Messaggio: fmt.Sprintf(formato, argomenti...)}
}

// ErrMostroNonTrovato: un id-mostro della richiesta non esiste (HTTP 404).
type ErrMostroNonTrovato struct{ ID string }

func (e *ErrMostroNonTrovato) Error() string {
	return fmt.Sprintf("mostro %q non trovato", e.ID)
}

// ErrBudgetNonDisponibile: la tabella dei budget nel database è incompleta.
var ErrBudgetNonDisponibile = errors.New("tabella dei budget di PE non disponibile")
