package incantesimi

import "errors"

var (
	ErrIncantesimoNotFound  = errors.New("incantesimo non trovato")
	ErrIncantesimoIDMissing = errors.New("id incantesimo mancante")
)
