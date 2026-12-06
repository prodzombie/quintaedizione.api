package incantesimi

import "context"

// Repository definisce l'accesso ai dati
type Repository interface {
	FindAll(ctx context.Context, filtri FiltriIncantesimi) ([]Incantesimo, int, error)
	FindByID(ctx context.Context, id string) (*Incantesimo, error)
}

// Service definisce la logica di business
type Service interface {
	GetAll(ctx context.Context, filtri FiltriIncantesimi) (*ListaIncantesimi, error)
	GetByID(ctx context.Context, id string) (*Incantesimo, error)
}

// FiltriIncantesimi contiene i parametri di ricerca
// dell'endpoint GET /incantesimi dello swagger
type FiltriIncantesimi struct {
	Nome                      *string
	Livello                   *int
	TempoDiLancio             *string
	Gittata                   *string
	Concentrazione            *bool
	Rituale                   *bool
	Componenti                []string
	ComponentiMateriali       *string
	ScuolaDiMagia             *string
	Durata                    *string
	Classi                    []string
	// ClassiAlmenoUna: con più classi, gli incantesimi di almeno una (unione)
	// invece che di tutte (classi-modo=almeno-una; esito 92)
	ClassiAlmenoUna           bool
	DocumentazioneRiferimento []string
	Sort                      *string
	Limit                     int
	Offset                    int
}
