package background

import "context"

// Repository definisce l'accesso ai dati
type Repository interface {
    FindAll(ctx context.Context, filtri FiltriBG) ([]Background, int, error)
    FindByID(ctx context.Context, id string) (*Background, error)
}

// Service definisce la logica di business
type Service interface {
    GetAll(ctx context.Context, filtri FiltriBG) (*ListaBackground, error)
    GetByID(ctx context.Context, id string) (*Background, error)
}

// FiltriBG contiene i parametri di ricerca dell'endpoint GET /background
type FiltriBG struct {
    Nome                      *string
    CaratteristicheAssociate  []string
    DocumentazioneRiferimento []string
    Sort                      *string
    Limit                     int
    Offset                    int
}