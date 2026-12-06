package talenti

import "errors"

var (
	ErrTalentoNotFound  = errors.New("talento non trovato")
	ErrTalentoIDMissing = errors.New("id talento mancante")
)