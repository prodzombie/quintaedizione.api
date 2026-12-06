package background

import "errors"

var (
    ErrBackgroundNotFound   = errors.New("background non trovato")
    ErrBackgroundIDMissing  = errors.New("id background mancante")
    ErrInvalidCaratteristica = errors.New("caratteristica non valida")
)