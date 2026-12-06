// Package habitat: gli habitat dei mostri (schema Habitat). Quelli del
// catalogo sono gli habitat standard del Manuale dei mostri 2024 (non
// vengono dall'SRD); gli utenti ne creano altri come contenuti di tipo
// habitat. Il profilo dà suggerimenti a chi crea un mostro.
package habitat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// TipoContenuto è il tipo di contenuto dell'archivio per gli habitat degli utenti.
const TipoContenuto = "habitat"

var ErrNonTrovato = errors.New("habitat non trovato")

// Habitat rappresenta lo schema Habitat dello swagger.
type Habitat struct {
	ID                        string   `json:"id"`
	Nome                      string   `json:"nome"`
	Descrizione               string   `json:"descrizione,omitempty"`
	DocumentazioneRiferimento string   `json:"documentazione-di-riferimento"`
	PianoDiEsistenza          *string  `json:"piano-di-esistenza,omitempty"`
	Profilo                   *Profilo `json:"profilo,omitempty"`
}

// DatiHabitat rappresenta lo schema DatiHabitat (il documento di un contenuto).
type DatiHabitat struct {
	Nome             string   `json:"nome"`
	Descrizione      string   `json:"descrizione,omitempty"`
	PianoDiEsistenza *string  `json:"piano-di-esistenza,omitempty"`
	Profilo          *Profilo `json:"profilo,omitempty"`
}

// Profilo rappresenta lo schema ProfiloHabitat.
type Profilo struct {
	Velocità     []string `json:"velocità,omitempty"`
	Sensi        []string `json:"sensi,omitempty"`
	TipiDiDanno  []string `json:"tipi-di-danno,omitempty"`
	Condizioni   []string `json:"condizioni,omitempty"`
	TipiCreatura []string `json:"tipi-creatura,omitempty"`
	// Tratti: tratti tipici dei mostri dell'habitat, da proporre
	Tratti []TrattoSuggerito `json:"tratti,omitempty"`
}

// TrattoSuggerito: un tratto tipico di un habitat.
type TrattoSuggerito struct {
	Nome        string `json:"nome"`
	Descrizione string `json:"descrizione,omitempty"`
	// IDMostro: il mostro del catalogo da cui vengono nome e testo
	IDMostro string `json:"id-mostro,omitempty"`
}

// Elenco è la risposta di GET /habitat (schema ElencoHabitat).
type Elenco struct {
	Pagina           int       `json:"pagina"`
	NumeroDiElementi int       `json:"numero-di-elementi"`
	Habitat          []Habitat `json:"habitat"`
}

// Filtri di GET /habitat.
type Filtri struct {
	Nome          string
	Limit, Offset int
}

type Repository interface {
	Elenca(ctx context.Context, f Filtri) ([]Habitat, int, error)
	Leggi(ctx context.Context, id string) (*Habitat, error)
}

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Elenca(ctx context.Context, f Filtri) (*Elenco, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 50
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	voci, totale, err := s.repo.Elenca(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("habitat.Elenca: %w", err)
	}
	if voci == nil {
		voci = []Habitat{}
	}
	return &Elenco{Pagina: f.Offset / f.Limit, NumeroDiElementi: totale, Habitat: voci}, nil
}

func (s *Service) Leggi(ctx context.Context, id string) (*Habitat, error) {
	h, err := s.repo.Leggi(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("habitat.Leggi: %w", err)
	}
	if h == nil {
		return nil, ErrNonTrovato
	}
	return h, nil
}

// Esiste dice se id è un habitat del catalogo.
func (s *Service) Esiste(ctx context.Context, id string) (bool, error) {
	h, err := s.repo.Leggi(ctx, id)
	return h != nil, err
}

// ValidaHabitatUtente controlla un habitat creato da un utente, per ciò che
// lo schema non può esprimere: niente proprietà in più (lo schema è condiviso
// con il catalogo), un nome, niente doppioni negli elenchi del profilo.
func ValidaHabitatUtente() func(ctx context.Context, dati json.RawMessage) (string, error) {
	return func(_ context.Context, dati json.RawMessage) (string, error) {
		var d DatiHabitat
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&d); err != nil {
			return "habitat non valido: " + strings.TrimPrefix(err.Error(), "json: "), nil
		}
		if strings.TrimSpace(d.Nome) == "" {
			return "il nome è obbligatorio", nil
		}
		if p := d.Profilo; p != nil {
			nomiTratti := []string{}
			for _, t := range p.Tratti {
				if strings.TrimSpace(t.Nome) == "" {
					return "profilo.tratti: ogni tratto deve avere un nome", nil
				}
				nomiTratti = append(nomiTratti, t.Nome)
			}
			for nome, elenco := range map[string][]string{"velocità": p.Velocità, "sensi": p.Sensi, "tipi-di-danno": p.TipiDiDanno, "condizioni": p.Condizioni, "tipi-creatura": p.TipiCreatura, "tratti": nomiTratti} {
				visti := map[string]bool{}
				for _, v := range elenco {
					k := strings.ToLower(strings.TrimSpace(v))
					if visti[k] {
						return fmt.Sprintf("profilo.%s: %q compare due volte", nome, v), nil
					}
					visti[k] = true
				}
			}
		}
		return "", nil
	}
}
