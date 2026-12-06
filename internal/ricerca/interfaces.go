package ricerca

import "context"

// Repository definisce le query cross-tabella per la ricerca
type Repository interface {
	Cerca(ctx context.Context, tipo TipoRicerca, req ContestoRicerca) ([]map[string]interface{}, int, error)
	// Suggerisci cerca q nei nomi dei tipi indicati (una sola query),
	// ordinando prima i nomi che iniziano con q, poi quelli con una parola
	// che inizia con q, poi gli altri che lo contengono.
	Suggerisci(ctx context.Context, q string, tipi []TipoRicerca, limit int) ([]Suggerimento, error)
}

// Service definisce la logica di business della ricerca
type Service interface {
	Ricerca(ctx context.Context, req ContestoRicerca) (RisultatoRicerca, error)
	Suggerisci(ctx context.Context, q string, tipi []string, limit int) (RispostaSuggerimenti, error)
}

type EntityLoader interface {
    LoadOggetti(ctx context.Context, ids []string) ([]map[string]interface{}, error)
    LoadIncantesimi(ctx context.Context, ids []string) ([]map[string]interface{}, error)
    LoadMostri(ctx context.Context, ids []string) ([]map[string]interface{}, error)
    LoadSpecie(ctx context.Context, ids []string) ([]map[string]interface{}, error)
    LoadClassi(ctx context.Context, ids []string) ([]map[string]interface{}, error)
    LoadSottoclassi(ctx context.Context, ids []string) ([]map[string]interface{}, error)
    LoadBackground(ctx context.Context, ids []string) ([]map[string]interface{}, error)
    LoadTalenti(ctx context.Context, ids []string) ([]map[string]interface{}, error)
    LoadMaestrie(ctx context.Context, ids []string) ([]map[string]interface{}, error)
    LoadCondizioni(ctx context.Context, ids []string) ([]map[string]interface{}, error)
    LoadRegole(ctx context.Context, ids []string) ([]map[string]interface{}, error)
}