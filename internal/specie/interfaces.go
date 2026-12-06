package specie

import "context"

// Repository definisce l'accesso ai dati
type Repository interface {
	FindAll(ctx context.Context, filtri FiltriSpecie) ([]Specie, int, error)
	FindByID(ctx context.Context, id string) (*Specie, error)
}

// Service definisce la logica di business
type Service interface {
	GetAll(ctx context.Context, filtri FiltriSpecie) (*ListaSpecie, error)
	GetByID(ctx context.Context, id string) (*Specie, error)
}

// FiltriSpecie contiene i parametri di ricerca
// dell'endpoint GET /specie dello swagger
type FiltriSpecie struct {
	Nome                      *string
	Taglia                    *string
	Tipo                      *string
	DocumentazioneRiferimento []string
	Sort                      *string
	Limit                     int
	Offset                    int
}