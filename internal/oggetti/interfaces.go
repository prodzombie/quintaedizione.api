package oggetti

import "context"

// OggettiFilters contiene tutti i parametri di filtro per la lista oggetti.
type OggettiFilters struct {
	Nome                        *string      `json:"nome,omitempty"`
	Tipo                        *TipoOggetto `json:"tipo,omitempty"`
	DocumentazioneDiRiferimento *string      `json:"documentazione-di-riferimento,omitempty"`
	Sort                        *string      `json:"sort,omitempty"`
	Limit                       int          `json:"$limit"`
	Offset                      int          `json:"$offset"`
}

// Repository definisce il contratto di accesso ai dati per gli oggetti.
// Qualsiasi implementazione (PostgreSQL, mock, in-memory) deve soddisfare
// questa interfaccia.
type Repository interface {
	// GetOggetti restituisce una lista paginata di oggetti in base ai filtri.
	// Restituisce la slice di Oggetto, il conteggio totale e un eventuale errore.
	GetOggetti(ctx context.Context, filters OggettiFilters) ([]Oggetto, int, error)

	// GetOggettoByID restituisce un singolo oggetto completo (con sotto-tipo
	// e proprietà magiche) identificato dall'ID univoco.
	GetOggettoByID(ctx context.Context, id string) (*Oggetto, error)
}

// Service definisce il contratto di business logic per il dominio oggetti.
// Il livello di trasporto (HTTP) dipende esclusivamente da questa interfaccia.
type Service interface {
	// GetOggetti restituisce la lista paginata di oggetti.
	GetOggetti(ctx context.Context, filters OggettiFilters) ([]Oggetto, int, error)

	// GetOggettoByID restituisce il dettaglio completo di un oggetto.
	GetOggettoByID(ctx context.Context, id string) (*Oggetto, error)
}
