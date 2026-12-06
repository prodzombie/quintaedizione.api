package archivio

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"testing"
	"time"
)

// repoFinto: l'archivio in memoria, con le stesse regole del database
type repoFinto struct {
	documenti map[string]Documento
	immagini  map[string]Immagine
}

func nuovoRepo() *repoFinto {
	return &repoFinto{documenti: map[string]Documento{}, immagini: map[string]Immagine{}}
}

func chiave(p Proprietario, parti ...string) string {
	return p.OwnerType + "/" + p.OwnerID + "/" + strings.Join(parti, "/")
}

func (r *repoFinto) Elenca(_ context.Context, p Proprietario, strumento string) ([]Riassunto, error) {
	var out []Riassunto
	for k, d := range r.documenti {
		if strings.HasPrefix(k, chiave(p, strumento)+"/") {
			out = append(out, Riassunto{ID: d.ID, Nome: d.Nome, Livello: d.Livello, Aggiornata: d.Aggiornato})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Aggiornata.After(out[j].Aggiornata) })
	return out, nil
}
func (r *repoFinto) Leggi(_ context.Context, p Proprietario, strumento, id string) (*Documento, error) {
	if d, ok := r.documenti[chiave(p, strumento, id)]; ok {
		return &d, nil
	}
	return nil, nil
}
func (r *repoFinto) Salva(_ context.Context, p Proprietario, d Documento) error {
	r.documenti[chiave(p, d.Strumento, d.ID)] = d
	return nil
}
func (r *repoFinto) Elimina(_ context.Context, p Proprietario, strumento, id string) (bool, error) {
	_, ok := r.documenti[chiave(p, strumento, id)]
	delete(r.documenti, chiave(p, strumento, id))
	return ok, nil
}
func (r *repoFinto) ContaDocumenti(_ context.Context, p Proprietario) (int, error) {
	n := 0
	for k := range r.documenti {
		if strings.HasPrefix(k, chiave(p)) {
			n++
		}
	}
	return n, nil
}
func (r *repoFinto) EsisteDocumento(_ context.Context, p Proprietario, strumento, id string) (bool, error) {
	_, ok := r.documenti[chiave(p, strumento, id)]
	return ok, nil
}
func (r *repoFinto) SalvaImmagine(_ context.Context, p Proprietario, i Immagine) error {
	r.immagini[chiave(p, i.Nome)] = i
	return nil
}
func (r *repoFinto) LeggiImmagine(_ context.Context, p Proprietario, nome string) (*Immagine, error) {
	if i, ok := r.immagini[chiave(p, nome)]; ok {
		return &i, nil
	}
	return nil, nil
}
func (r *repoFinto) ContaImmagini(_ context.Context, p Proprietario) (int, error) {
	n := 0
	for k := range r.immagini {
		if strings.HasPrefix(k, chiave(p)) {
			n++
		}
	}
	return n, nil
}

var (
	anna  = Proprietario{OwnerType: "client", OwnerID: "anna"}
	bruno = Proprietario{OwnerType: "client", OwnerID: "bruno"}
)

func TestDocumenti(t *testing.T) {
	ctx := context.Background()
	s := NewService(nuovoRepo())
	ora := time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC)
	s.adesso = func() time.Time { return ora }

	salvato, err := s.Salva(ctx, anna, "mostri", "goblin", []byte(`{"testo":{"nome":"Goblin","livello":1},"id":"altro","stile":{"colore":"#fff"}}`))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]interface{}
	json.Unmarshal(salvato, &doc)
	// l'archivio fissa id e aggiornata, il resto resta com'è
	if doc["id"] != "goblin" || doc["aggiornata"] != "2026-11-23T10:00:00Z" || doc["stile"].(map[string]interface{})["colore"] != "#fff" {
		t.Errorf("documento salvato: %s", salvato)
	}
	elenco, _ := s.Elenca(ctx, anna, "mostri")
	if len(elenco) != 1 || elenco[0].Nome != "Goblin" || elenco[0].Livello != 1 {
		t.Errorf("elenco: %+v", elenco)
	}
	// ogni proprietario vede solo i suoi documenti, divisi per strumento
	if e, _ := s.Elenca(ctx, bruno, "mostri"); len(e) != 0 {
		t.Errorf("bruno vede i documenti di anna: %+v", e)
	}
	if e, _ := s.Elenca(ctx, anna, "oggetti"); len(e) != 0 {
		t.Errorf("gli strumenti si mescolano: %+v", e)
	}
	if _, err := s.Leggi(ctx, bruno, "mostri", "goblin"); !errors.Is(err, ErrNonTrovato) {
		t.Errorf("bruno legge il documento di anna: %v", err)
	}
	if err := s.Elimina(ctx, anna, "mostri", "goblin"); err != nil {
		t.Errorf("elimina: %v", err)
	}
	if err := s.Elimina(ctx, anna, "mostri", "goblin"); !errors.Is(err, ErrNonTrovato) {
		t.Errorf("elimina due volte: %v", err)
	}

	var richiesta *ErrRichiesta
	for nome, c := range map[string]struct{ strumento, id, corpo string }{
		"non un oggetto":       {"mostri", "x", `[1,2]`},
		"JSON rotto":           {"mostri", "x", `{`},
		"id non valido":        {"mostri", "a/b", `{}`},
		"strumento non valido": {"Mostri", "x", `{}`},
	} {
		if _, err := s.Salva(ctx, anna, c.strumento, c.id, []byte(c.corpo)); !errors.As(err, &richiesta) {
			t.Errorf("%s: accettato (%v)", nome, err)
		}
	}
}

func TestTettoDocumenti(t *testing.T) {
	ctx := context.Background()
	repo := nuovoRepo()
	for i := 0; i < MaxDocumentiPerProprietario; i++ {
		repo.documenti[chiave(anna, "mostri", string(rune('a'+i%26))+strings.Repeat("x", i/26))] = Documento{}
	}
	s := NewService(repo)
	var richiesta *ErrRichiesta
	if _, err := s.Salva(ctx, anna, "mostri", "nuovo", []byte(`{}`)); !errors.As(err, &richiesta) {
		t.Errorf("oltre il tetto: %v", err)
	}
	// un documento che c'è già si può sempre aggiornare
	if _, err := s.Salva(ctx, anna, "mostri", "a", []byte(`{}`)); err != nil {
		t.Errorf("aggiornamento oltre il tetto: %v", err)
	}
}

func TestImmagini(t *testing.T) {
	ctx := context.Background()
	s := NewService(nuovoRepo())
	png := []byte("\x89PNG\r\n\x1a\n" + strings.Repeat("\x00", 32))
	nome, err := s.SalvaImmagine(ctx, anna, png)
	if err != nil || !reImmagine.MatchString(nome) || !strings.HasSuffix(nome, ".png") {
		t.Fatalf("nome %q, %v", nome, err)
	}
	// la stessa immagine ha lo stesso nome
	if altro, _ := s.SalvaImmagine(ctx, anna, png); altro != nome {
		t.Errorf("la stessa immagine ha due nomi: %s, %s", nome, altro)
	}
	img, err := s.LeggiImmagine(ctx, anna, nome)
	if err != nil || img.Tipo != "image/png" || len(img.Contenuto) != len(png) {
		t.Errorf("lettura: %+v %v", img, err)
	}
	if _, err := s.LeggiImmagine(ctx, bruno, nome); !errors.Is(err, ErrNonTrovato) {
		t.Errorf("bruno legge l'immagine di anna: %v", err)
	}
	var richiesta *ErrRichiesta
	if _, err := s.SalvaImmagine(ctx, anna, []byte("non sono un'immagine")); !errors.As(err, &richiesta) {
		t.Errorf("testo accettato come immagine: %v", err)
	}
	if _, err := s.LeggiImmagine(ctx, anna, "../segreto"); !errors.As(err, &richiesta) {
		t.Errorf("nome non valido accettato: %v", err)
	}
}
