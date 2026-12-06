package regole

import "context"

// Repository definisce l'accesso ai dati
type Repository interface {
    FindAll(ctx context.Context, filtri FiltriBG) ([]Regola, int, error)
    FindByID(ctx context.Context, id string) (*Regola, error)
}

// Service definisce la logica di business
type Service interface {
    GetAll(ctx context.Context, filtri FiltriBG) (*ListaRegole, error)
    GetByID(ctx context.Context, id string) (*Regola, error)
}

// FiltriBG contiene i parametri di ricerca dell'endpoint GET /regole
type FiltriBG struct {
    Nome                      *string
    DocumentazioneRiferimento []string
    Sort                      *string
    Limit                     int
    Offset                    int
}