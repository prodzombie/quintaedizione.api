package regole

import "errors"

var (
    ErrRegolaNotFound  = errors.New("regola non trovata")
    ErrRegolaIDMissing = errors.New("id regola mancante")
)