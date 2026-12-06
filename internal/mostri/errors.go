package mostri

import "errors"

var (
	ErrMostroNotFound  = errors.New("mostro non trovato")
	ErrMostroIDMissing = errors.New("id mostro mancante")
)
