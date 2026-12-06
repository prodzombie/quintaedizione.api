package maestrie

import "context"

// Repository definisce l'accesso ai dati
type Repository interface {
    FindAll(ctx context.Context, filtri FiltriBG) ([]Maestria, int, error)
    FindByID(ctx context.Context, id string) (*Maestria, error)
}

// Service definisce la logica di business
type Service interface {
    GetAll(ctx context.Context, filtri FiltriBG) (*ListaMaestrie, error)
    GetByID(ctx context.Context, id string) (*Maestria, error)
}

// FiltriBG contiene i parametri di ricerca dell'endpoint GET /maestrie
type FiltriBG struct {
    Nome                      *string
    Arma                      *string
    DocumentazioneRiferimento []string
    Sort                      *string
    Limit                     int
    Offset                    int
}