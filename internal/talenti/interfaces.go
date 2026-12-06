package talenti

import "context"

// Repository definisce l'accesso ai dati
type Repository interface {
	FindAll(ctx context.Context, filtri FiltriTalenti) ([]Talento, int, error)
	FindByID(ctx context.Context, id string) (*Talento, error)
}

// Service definisce la logica di business
type Service interface {
	GetAll(ctx context.Context, filtri FiltriTalenti) (*ListaTalenti, error)
	GetByID(ctx context.Context, id string) (*Talento, error)
}

// FiltriTalenti contiene i parametri di ricerca
// dell'endpoint GET /talenti dello swagger
type FiltriTalenti struct {
	Nome                      *string
	Categoria                 *string
	Ripetibile                *bool
	DocumentazioneRiferimento []string
	Sort                      *string
	Limit                     int
	Offset                    int
}