package linguaggi

import "context"

// Repository definisce l'accesso ai dati
type Repository interface {
    FindAll(ctx context.Context, filtri FiltriBG) ([]Linguaggio, int, error)
    FindByID(ctx context.Context, id string) (*Linguaggio, error)
}

// Service definisce la logica di business
type Service interface {
    GetAll(ctx context.Context, filtri FiltriBG) (*ListaLinguaggi, error)
    GetByID(ctx context.Context, id string) (*Linguaggio, error)
}

// FiltriBG contiene i parametri di ricerca dell'endpoint GET /linguaggi
type FiltriBG struct {
    Nome                      *string
    SpecieAssociata           *string
    DocumentazioneRiferimento []string
    Sort                      *string
    Limit                     int
    Offset                    int
}