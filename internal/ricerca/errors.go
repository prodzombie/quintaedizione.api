package ricerca

import "errors"

var (
	ErrTipiMancanti      = errors.New("il campo 'tipi' è obbligatorio e non può essere vuoto")
	ErrTipoNonValido     = errors.New("tipo non valido")
	ErrCondizioneNonValida = errors.New("condizione non valida: usare 'and' o 'or'")
	ErrSortNonValido     = errors.New("sort non valido: usare 'asc' o 'desc'")
	ErrQueryTroppoCorta  = errors.New("il parametro 'q' deve avere almeno 2 caratteri")
)