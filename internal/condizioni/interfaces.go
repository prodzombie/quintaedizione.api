package condizioni

import "context"

// Repository definisce l'accesso ai dati
type Repository interface {
    FindAll(ctx context.Context, filtri FiltriBG) ([]Condizione, int, error)
    FindByID(ctx context.Context, id string) (*Condizione, error)
}

// Service definisce la logica di business
type Service interface {
    GetAll(ctx context.Context, filtri FiltriBG) (*ListaCondizioni, error)
    GetByID(ctx context.Context, id string) (*Condizione, error)
}

// FiltriBG contiene i parametri di ricerca dell'endpoint GET /condizioni
type FiltriBG struct {
    Nome                      *string
    DocumentazioneRiferimento []string
    Sort                      *string
    Limit                     int
    Offset                    int
}