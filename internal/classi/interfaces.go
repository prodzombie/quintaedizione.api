package classi

import "context"

type Repository interface {
	// Classi
	FindAll(ctx context.Context, filtri FiltriClassi) ([]Classe, int, error)
	FindByID(ctx context.Context, id string) (*Classe, error)

	// Sottoclassi (annidate sotto classe)
	FindSottoclassiByClasse(ctx context.Context, idClasse string, filtri FiltriSottoclassi) ([]SottoClasse, int, error)
	FindSottoclasseByID(ctx context.Context, idClasse string, idSottoclasse string) (*SottoClasse, error)
	FindSottoclassiByID(ctx context.Context, idSottoclasse string) (*SottoClasse, error)
}

type Service interface {
	// Classi
	GetAll(ctx context.Context, filtri FiltriClassi) (*ListaClassi, error)
	GetByID(ctx context.Context, id string) (*Classe, error)

	// Sottoclassi (annidate sotto classe)
	GetSottoclassiByClasse(ctx context.Context, idClasse string, filtri FiltriSottoclassi) (*ListaSottoclassi, error)
	GetSottoclasseByID(ctx context.Context, idClasse string, idSottoclasse string) (*SottoClasse, error)
	GetSottoclassiByID(ctx context.Context, idSottoclasse string) (*SottoClasse, error)
}

type FiltriClassi struct {
	Nome                      *string
	DadoVita                  *string
	DocumentazioneRiferimento []string
	Sort                      *string
	Limit                     int
	Offset                    int
}

type FiltriSottoclassi struct {
	Nome                      *string
	DocumentazioneRiferimento []string
	Sort                      *string
	Limit                     int
	Offset                    int
}
