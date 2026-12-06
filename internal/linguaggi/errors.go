package linguaggi

import "errors"

var (
    ErrLinguaggioNotFound  = errors.New("linguaggio non trovato")
    ErrLinguaggioIDMissing = errors.New("id linguaggio mancante")
)