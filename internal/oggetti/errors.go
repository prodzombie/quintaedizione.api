package oggetti

import "fmt"

// DomainError rappresenta un errore di dominio con codice HTTP associato.
type DomainError struct {
	Code    int    `json:"-"`
	Type    string `json:"tipo"`
	Message string `json:"messaggio"`
}

// Error implementa l'interfaccia error.
func (e *DomainError) Error() string {
	return e.Message
}

// ErrOggettoNotFound restituisce un errore 404 per un oggetto non trovato.
func ErrOggettoNotFound(id string) *DomainError {
	return &DomainError{
		Code:    404,
		Type:    "OGGETTO_NON_TROVATO",
		Message: fmt.Sprintf("nessun oggetto trovato con id: %s", id),
	}
}

// ErrBadRequest restituisce un errore 400 per una richiesta malformata.
func ErrBadRequest(messaggio string) *DomainError {
	return &DomainError{
		Code:    400,
		Type:    "RICHIESTA_NON_VALIDA",
		Message: messaggio,
	}
}

// ErrInternal restituisce un errore 500 per un problema interno al server.
func ErrInternal(messaggio string) *DomainError {
	return &DomainError{
		Code:    500,
		Type:    "ERRORE_INTERNO",
		Message: messaggio,
	}
}

// IsDomainError verifica se un errore è un DomainError e ne restituisce
// il riferimento. Utile per il livello di trasporto.
func IsDomainError(err error) (*DomainError, bool) {
	de, ok := err.(*DomainError)
	return de, ok
}
