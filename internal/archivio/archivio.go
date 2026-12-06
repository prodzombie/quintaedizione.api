// Package archivio è l'archivio delle applicazioni: i documenti che
// un'applicazione salva per conto di chi la usa (lo Studio: carte con il loro
// stile, bozze delle classi, schede, incontri del tracciatore) e le immagini
// caricate. A differenza dei contenuti degli utenti (internal/contenuti) i
// documenti non hanno uno schema dell'API né un ciclo di pubblicazione: sono
// oggetti JSON dell'applicazione, divisi per strumento, e li vede solo chi li
// ha salvati.
//
// Un documento segue le regole dell'archivio su file che sostituisce: è un
// oggetto JSON; l'archivio ne fissa "id" e "aggiornata"; per l'elenco legge
// "testo.nome" e "testo.livello".
package archivio

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"time"
)

const (
	MaxDocumento = 2 << 20  // 2 MB di JSON
	MaxImmagine  = 15 << 20 // 15 MB
	// tetti per proprietario: proteggono il database
	MaxDocumentiPerProprietario = 5000
	MaxImmaginiPerProprietario  = 2000
)

var (
	reStrumento = regexp.MustCompile(`^[a-z]{1,32}$`)
	reID        = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)
	reImmagine  = regexp.MustCompile(`^[0-9a-f]{32}\.(png|jpg|webp|gif)$`)
	estensioni  = map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp", "image/gif": "gif"}

	// ErrNonTrovato: il documento o l'immagine non esiste per chi chiama (404)
	ErrNonTrovato = errors.New("non trovato")
)

// ErrRichiesta: richiesta non valida (400).
type ErrRichiesta struct{ Messaggio string }

func (e *ErrRichiesta) Error() string { return e.Messaggio }

func errRichiesta(formato string, argomenti ...interface{}) error {
	return &ErrRichiesta{Messaggio: fmt.Sprintf(formato, argomenti...)}
}

// Proprietario è chi possiede documenti e immagini (dai claims del token).
type Proprietario struct {
	OwnerType string
	OwnerID   string
}

// Riassunto è la voce di un documento nell'elenco.
type Riassunto struct {
	ID         string    `json:"id"`
	Nome       string    `json:"nome"`
	Livello    int       `json:"livello"`
	Aggiornata time.Time `json:"aggiornata"`
}

// Documento è un documento salvato.
type Documento struct {
	Strumento, ID string
	Nome          string
	Livello       int
	Dati          json.RawMessage
	Aggiornato    time.Time
}

// Immagine è un'immagine caricata.
type Immagine struct {
	Nome      string
	Tipo      string
	Contenuto []byte
}

// Repository è la persistenza dell'archivio.
type Repository interface {
	Elenca(ctx context.Context, p Proprietario, strumento string) ([]Riassunto, error)
	Leggi(ctx context.Context, p Proprietario, strumento, id string) (*Documento, error)
	Salva(ctx context.Context, p Proprietario, d Documento) error
	Elimina(ctx context.Context, p Proprietario, strumento, id string) (bool, error)
	ContaDocumenti(ctx context.Context, p Proprietario) (int, error)
	EsisteDocumento(ctx context.Context, p Proprietario, strumento, id string) (bool, error)

	SalvaImmagine(ctx context.Context, p Proprietario, i Immagine) error
	LeggiImmagine(ctx context.Context, p Proprietario, nome string) (*Immagine, error)
	ContaImmagini(ctx context.Context, p Proprietario) (int, error)
}

// Service è la logica dell'archivio.
type Service struct {
	repo   Repository
	adesso func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, adesso: func() time.Time { return time.Now().UTC() }}
}

func controlla(strumento, id string) error {
	if !reStrumento.MatchString(strumento) {
		return errRichiesta("strumento non valido: da 1 a 32 lettere minuscole")
	}
	if id != "" && !reID.MatchString(id) {
		return errRichiesta("id del documento non valido: da 1 a 64 tra lettere, cifre e trattini")
	}
	return nil
}

func (s *Service) Elenca(ctx context.Context, p Proprietario, strumento string) ([]Riassunto, error) {
	if err := controlla(strumento, ""); err != nil {
		return nil, err
	}
	out, err := s.repo.Elenca(ctx, p, strumento)
	if err != nil {
		return nil, err
	}
	if out == nil {
		out = []Riassunto{}
	}
	return out, nil
}

func (s *Service) Leggi(ctx context.Context, p Proprietario, strumento, id string) (json.RawMessage, error) {
	if err := controlla(strumento, id); err != nil {
		return nil, err
	}
	d, err := s.repo.Leggi(ctx, p, strumento, id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, ErrNonTrovato
	}
	return d.Dati, nil
}

// Salva scrive il documento (un oggetto JSON) e restituisce ciò che è stato
// salvato, con "id" e "aggiornata" fissati dall'archivio.
func (s *Service) Salva(ctx context.Context, p Proprietario, strumento, id string, corpo []byte) (json.RawMessage, error) {
	if err := controlla(strumento, id); err != nil {
		return nil, err
	}
	if len(corpo) > MaxDocumento {
		return nil, errRichiesta("documento troppo grande (massimo %d MB)", MaxDocumento>>20)
	}
	var doc map[string]interface{}
	if err := json.Unmarshal(corpo, &doc); err != nil || doc == nil {
		return nil, errRichiesta("il documento deve essere un oggetto JSON")
	}
	esiste, err := s.repo.EsisteDocumento(ctx, p, strumento, id)
	if err != nil {
		return nil, err
	}
	if !esiste {
		quanti, err := s.repo.ContaDocumenti(ctx, p)
		if err != nil {
			return nil, err
		}
		if quanti >= MaxDocumentiPerProprietario {
			return nil, errRichiesta("raggiunto il numero massimo di documenti (%d): cancellane qualcuno", MaxDocumentiPerProprietario)
		}
	}
	ora := s.adesso()
	doc["id"] = id
	doc["aggiornata"] = ora.Format(time.RFC3339)
	nome, livello := "", 0
	if testo, ok := doc["testo"].(map[string]interface{}); ok {
		nome, _ = testo["nome"].(string)
		if n, ok := testo["livello"].(float64); ok {
			livello = int(n)
		}
	}
	if r := []rune(nome); len(r) > 200 {
		nome = string(r[:200])
	}
	dati, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Salva(ctx, p, Documento{Strumento: strumento, ID: id, Nome: nome, Livello: livello, Dati: dati, Aggiornato: ora}); err != nil {
		return nil, err
	}
	return dati, nil
}

func (s *Service) Elimina(ctx context.Context, p Proprietario, strumento, id string) error {
	if err := controlla(strumento, id); err != nil {
		return err
	}
	trovato, err := s.repo.Elimina(ctx, p, strumento, id)
	if err != nil {
		return err
	}
	if !trovato {
		return ErrNonTrovato
	}
	return nil
}

// SalvaImmagine salva un'immagine e ne restituisce il nome: l'impronta del
// contenuto con l'estensione, quindi caricare due volte la stessa immagine non
// la duplica.
func (s *Service) SalvaImmagine(ctx context.Context, p Proprietario, dati []byte) (string, error) {
	if len(dati) == 0 {
		return "", errRichiesta("immagine vuota")
	}
	if len(dati) > MaxImmagine {
		return "", errRichiesta("immagine troppo grande (massimo %d MB)", MaxImmagine>>20)
	}
	tipo := http.DetectContentType(dati)
	ext, ok := estensioni[tipo]
	if !ok {
		return "", errRichiesta("formato d'immagine non supportato (PNG, JPEG, WebP o GIF)")
	}
	somma := sha256.Sum256(dati)
	nome := hex.EncodeToString(somma[:16]) + "." + ext
	if esistente, err := s.repo.LeggiImmagine(ctx, p, nome); err != nil {
		return "", err
	} else if esistente != nil {
		return nome, nil
	}
	quante, err := s.repo.ContaImmagini(ctx, p)
	if err != nil {
		return "", err
	}
	if quante >= MaxImmaginiPerProprietario {
		return "", errRichiesta("raggiunto il numero massimo di immagini (%d)", MaxImmaginiPerProprietario)
	}
	if err := s.repo.SalvaImmagine(ctx, p, Immagine{Nome: nome, Tipo: tipo, Contenuto: dati}); err != nil {
		return "", err
	}
	return nome, nil
}

func (s *Service) LeggiImmagine(ctx context.Context, p Proprietario, nome string) (*Immagine, error) {
	if !reImmagine.MatchString(nome) {
		return nil, errRichiesta("nome d'immagine non valido")
	}
	i, err := s.repo.LeggiImmagine(ctx, p, nome)
	if err != nil {
		return nil, err
	}
	if i == nil {
		return nil, ErrNonTrovato
	}
	return i, nil
}
