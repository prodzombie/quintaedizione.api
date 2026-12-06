package classi

import "errors"

var (
	ErrClasseNotFound       = errors.New("classe non trovata")
	ErrClasseIDMissing      = errors.New("id classe mancante")
	ErrSottoclasseNotFound  = errors.New("sottoclasse non trovata")
	ErrSottoclasseIDMissing = errors.New("id sottoclasse mancante")
)
