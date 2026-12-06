package specie

import "errors"

var (
	ErrSpecieNotFound  = errors.New("specie non trovata")
	ErrSpecieIDMissing = errors.New("id specie mancante")
)