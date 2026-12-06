package mostri

import "context"

// Repository definisce l'accesso ai dati
type Repository interface {
	FindAll(ctx context.Context, filtri FiltriMostri) ([]Mostro, int, error)
	FindByID(ctx context.Context, id string) (*Mostro, error)
}

// Service definisce la logica di business
type Service interface {
	GetAll(ctx context.Context, filtri FiltriMostri) (*ListaMostri, error)
	GetByID(ctx context.Context, id string) (*Mostro, error)
}

// FiltriMostri contiene i parametri di ricerca dell'endpoint GET /mostri
type FiltriMostri struct {
	Nome         *string
	TipoCreatura *string
	// Habitat: i mostri del catalogo non ne hanno (l'SRD non lo dà): con
	// questo filtro l'elenco è vuoto
	Habitat                   *string
	GradoSfida                *float64
	DocumentazioneRiferimento []string
	Sort                      *string
	Limit                     int
	Offset                    int
}
