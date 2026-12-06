package contenuti

import (
	"context"
	"encoding/json"
)

// Repository conserva i contenuti. Non applica regole di visibilità o di
// stato, che stanno nel Service.
type Repository interface {
	Inserisci(ctx context.Context, c Contenuto) error
	// Trova restituisce nil se l'id non esiste.
	Trova(ctx context.Context, id string) (*Contenuto, error)
	// Aggiorna scrive nome, dati, stato, nota e date del contenuto.
	Aggiorna(ctx context.Context, c Contenuto, decisoDa string) error
	Elimina(ctx context.Context, id string) error
	// Elenca applica i filtri per chi chiama; restituisce la pagina e il totale.
	Elenca(ctx context.Context, chi Chiamante, f Filtri) ([]Contenuto, int, error)
	ContaDi(ctx context.Context, ownerType, ownerID string) (int, error)
}

// Validatore controlla che i dati di un contenuto rispettino lo schema del
// suo tipo. Restituisce ErrRichiesta se il tipo è sconosciuto o i dati non
// sono validi.
type Validatore interface {
	Valida(ctx context.Context, tipo string, dati json.RawMessage) error
	// Normalizza restituisce i dati, già validi, nella forma da conservare;
	// id è l'identificativo del contenuto a cui appartengono.
	Normalizza(ctx context.Context, tipo, id string, dati json.RawMessage) (json.RawMessage, error)
}

// Service applica visibilità e ciclo di pubblicazione.
type Service interface {
	Crea(ctx context.Context, chi Chiamante, req NuovoContenuto) (Contenuto, error)
	Leggi(ctx context.Context, chi Chiamante, id string) (Contenuto, error)
	Elenca(ctx context.Context, chi Chiamante, f Filtri) (Elenco, error)
	Modifica(ctx context.Context, chi Chiamante, id string, req ModificaContenuto) (Contenuto, error)
	Elimina(ctx context.Context, chi Chiamante, id string) error
	RichiediPubblicazione(ctx context.Context, chi Chiamante, id string) (Contenuto, error)
	Decidi(ctx context.Context, chi Chiamante, id string, d Decisione) (Contenuto, error)
}
