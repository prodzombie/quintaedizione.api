package deck

import (
	"context"
	"fmt"

	"quintaedizione.api/internal/contenuti"
)

// ErrRichiesta è un errore dovuto ai dati della richiesta (HTTP 400).
type ErrRichiesta struct{ Messaggio string }

func (e *ErrRichiesta) Error() string { return e.Messaggio }

func errRichiesta(formato string, argomenti ...interface{}) error {
	return &ErrRichiesta{Messaggio: fmt.Sprintf(formato, argomenti...)}
}

// Repository legge dal catalogo ciò che serve ai mazzi.
type Repository interface {
	// SlotClasse restituisce nil se la classe non esiste.
	SlotClasse(ctx context.Context, idClasse string, livello int) (*SlotClasse, error)
	// Sottoclasse restituisce nil se la sottoclasse non esiste.
	Sottoclasse(ctx context.Context, id string) (*Sottoclasse, error)
	// IncantesimiDiClassi restituisce gli incantesimi che stanno nella lista
	// di almeno una delle classi; documenti vuoto = tutti i documenti.
	IncantesimiDiClassi(ctx context.Context, idClassi, documenti []string) ([]IncantesimoCatalogo, error)
	// IncantesimiDiSottoclasse restituisce gli id degli incantesimi sempre
	// preparati che la sottoclasse dà fino a quel livello di classe.
	IncantesimiDiSottoclasse(ctx context.Context, idSottoclasse string, livelloClasse int) ([]string, error)
	// IncantesimiPerID restituisce le voci degli id che esistono.
	IncantesimiPerID(ctx context.Context, ids []string) ([]IncantesimoCatalogo, error)
	// NomiClassi restituisce id → nome di tutte le classi.
	NomiClassi(ctx context.Context) (map[string]string, error)
}

// Service espone gli incantesimi disponibili e le carte.
type Service interface {
	Disponibili(ctx context.Context, chi contenuti.Chiamante, req RichiestaDisponibili) (Disponibili, error)
	Carte(ctx context.Context, chi contenuti.Chiamante, req RichiestaCarte) (Carte, error)
}
