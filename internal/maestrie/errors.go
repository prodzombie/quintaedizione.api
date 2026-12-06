package maestrie

import "errors"

var (
    ErrMaestriaNotFound  = errors.New("maestria non trovata")
    ErrMaestriaIDMissing = errors.New("id maestria mancante")
)