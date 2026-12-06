package contenuti

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"testing"
)

// repoMemoria è un Repository in memoria con le stesse regole di ambito di
// quello su Postgres.
type repoMemoria struct{ voci map[string]Contenuto }

func (r *repoMemoria) Inserisci(_ context.Context, c Contenuto) error { r.voci[c.ID] = c; return nil }
func (r *repoMemoria) Trova(_ context.Context, id string) (*Contenuto, error) {
	c, ok := r.voci[id]
	if !ok {
		return nil, nil
	}
	return &c, nil
}
func (r *repoMemoria) Aggiorna(_ context.Context, c Contenuto, _ string) error {
	r.voci[c.ID] = c
	return nil
}
func (r *repoMemoria) Elimina(_ context.Context, id string) error { delete(r.voci, id); return nil }
func (r *repoMemoria) ContaDi(_ context.Context, ot, oid string) (int, error) {
	n := 0
	for _, c := range r.voci {
		if c.OwnerType == ot && c.OwnerID == oid {
			n++
		}
	}
	return n, nil
}
func (r *repoMemoria) Elenca(_ context.Context, chi Chiamante, f Filtri) ([]Contenuto, int, error) {
	var out []Contenuto
	for _, c := range r.voci {
		visibile := false
		switch f.Ambito {
		case AmbitoMiei:
			visibile = c.di(chi)
		case AmbitoPubblici:
			visibile = c.Stato == StatoPubblico
		case AmbitoInAttesa:
			visibile = c.Stato == StatoInAttesa
		default:
			visibile = c.di(chi) || c.Stato == StatoPubblico
		}
		if visibile && (f.Tipo == "" || c.Tipo == f.Tipo) && strings.Contains(strings.ToLower(c.Nome), strings.ToLower(f.Nome)) {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, len(out), nil
}

// validatoreFinto accetta il tipo "incontro" con dati che contengono "livelli".
type validatoreFinto struct{}

func (validatoreFinto) Valida(_ context.Context, tipo string, dati json.RawMessage) error {
	if tipo != "incontro" {
		return errRichiesta("tipo di contenuto non valido: %q", tipo)
	}
	if !strings.Contains(string(dati), "livelli") {
		return errRichiesta("dati non conformi")
	}
	return nil
}

func (validatoreFinto) Normalizza(_ context.Context, _, _ string, dati json.RawMessage) (json.RawMessage, error) {
	return dati, nil
}

var (
	anna  = Chiamante{OwnerType: "utente", OwnerID: "anna"}
	bruno = Chiamante{OwnerType: "utente", OwnerID: "bruno"}
	admin = Chiamante{OwnerType: "utente", OwnerID: "capo", Admin: true}
	dati  = json.RawMessage(`{"livelli":[1,1]}`)
)

func nuovo(t *testing.T) (Service, *repoMemoria) {
	t.Helper()
	repo := &repoMemoria{voci: map[string]Contenuto{}}
	return NewService(repo, validatoreFinto{}), repo
}

func crea(t *testing.T, s Service, chi Chiamante, nome string) Contenuto {
	t.Helper()
	c, err := s.Crea(context.Background(), chi, NuovoContenuto{Tipo: "incontro", Nome: nome, Dati: dati})
	if err != nil {
		t.Fatalf("Crea: %v", err)
	}
	return c
}

func TestCiclo_PrivatoInAttesaPubblico(t *testing.T) {
	s, _ := nuovo(t)
	ctx := context.Background()
	c := crea(t, s, anna, "  Imboscata  ")
	if c.Stato != StatoPrivato || !c.Mio || c.Nome != "Imboscata" || c.DocumentazioneRiferimento != DocumentazioneRiferimento {
		t.Fatalf("appena creato: %+v", c)
	}
	// privato: lo vede solo il proprietario (e un amministratore)
	if _, err := s.Leggi(ctx, bruno, c.ID); !errors.Is(err, ErrNonTrovato) {
		t.Errorf("un altro utente legge un contenuto privato: %v", err)
	}
	if _, err := s.Leggi(ctx, admin, c.ID); err != nil {
		t.Errorf("l'amministratore non legge un contenuto privato: %v", err)
	}
	// la decisione richiede che sia in attesa
	var es *ErrStato
	if _, err := s.Decidi(ctx, admin, c.ID, Decisione{Esito: EsitoApprovato}); !errors.As(err, &es) {
		t.Errorf("approvato un contenuto mai proposto: %v", err)
	}
	c, err := s.RichiediPubblicazione(ctx, anna, c.ID)
	if err != nil || c.Stato != StatoInAttesa || c.RichiestoIl == nil {
		t.Fatalf("richiesta di pubblicazione: %+v, %v", c, err)
	}
	if _, err := s.RichiediPubblicazione(ctx, anna, c.ID); !errors.As(err, &es) {
		t.Errorf("seconda richiesta accettata: %v", err)
	}
	// in attesa non è ancora visibile agli altri
	if _, err := s.Leggi(ctx, bruno, c.ID); !errors.Is(err, ErrNonTrovato) {
		t.Errorf("un contenuto in attesa è visibile a tutti: %v", err)
	}
	// solo un amministratore decide
	if _, err := s.Decidi(ctx, anna, c.ID, Decisione{Esito: EsitoApprovato}); !errors.Is(err, ErrVietato) {
		t.Errorf("il proprietario si è approvato da solo: %v", err)
	}
	c, err = s.Decidi(ctx, admin, c.ID, Decisione{Esito: EsitoApprovato, Nota: "bello"})
	if err != nil || c.Stato != StatoPubblico || c.DecisoIl == nil {
		t.Fatalf("approvazione: %+v, %v", c, err)
	}
	// pubblico: lo vedono tutti, ma la nota di revisione no
	visto, err := s.Leggi(ctx, bruno, c.ID)
	if err != nil || visto.Mio || visto.NotaRevisione != nil {
		t.Errorf("letto da un altro: %+v, %v", visto, err)
	}
	if mio, _ := s.Leggi(ctx, anna, c.ID); mio.NotaRevisione == nil || *mio.NotaRevisione != "bello" {
		t.Errorf("il proprietario non vede la nota: %+v", mio)
	}
}

func TestModifica_RiportaAPrivato(t *testing.T) {
	s, _ := nuovo(t)
	ctx := context.Background()
	c := crea(t, s, anna, "Imboscata")
	s.RichiediPubblicazione(ctx, anna, c.ID)
	s.Decidi(ctx, admin, c.ID, Decisione{Esito: EsitoApprovato})
	nome := "Imboscata notturna"
	c, err := s.Modifica(ctx, anna, c.ID, ModificaContenuto{Nome: &nome})
	if err != nil || c.Stato != StatoPrivato || c.Nome != nome || c.RichiestoIl != nil || c.DecisoIl != nil {
		t.Fatalf("modifica di un contenuto pubblico: %+v, %v", c, err)
	}
	if _, err := s.Leggi(ctx, bruno, c.ID); !errors.Is(err, ErrNonTrovato) {
		t.Errorf("dopo la modifica è ancora visibile agli altri: %v", err)
	}
	// né un altro utente né l'amministratore riscrivono i contenuti altrui
	if _, err := s.Modifica(ctx, admin, c.ID, ModificaContenuto{Nome: &nome}); !errors.Is(err, ErrVietato) {
		t.Errorf("l'amministratore ha modificato un contenuto altrui: %v", err)
	}
	if _, err := s.Modifica(ctx, bruno, c.ID, ModificaContenuto{Nome: &nome}); !errors.Is(err, ErrNonTrovato) {
		t.Errorf("un altro utente ha raggiunto un contenuto privato: %v", err)
	}
}

func TestRifiuto_ERichiestaNuova(t *testing.T) {
	s, _ := nuovo(t)
	ctx := context.Background()
	c := crea(t, s, anna, "Imboscata")
	s.RichiediPubblicazione(ctx, anna, c.ID)
	c, err := s.Decidi(ctx, admin, c.ID, Decisione{Esito: EsitoRifiutato, Nota: "troppi draghi"})
	if err != nil || c.Stato != StatoRifiutato || c.NotaRevisione == nil {
		t.Fatalf("rifiuto: %+v, %v", c, err)
	}
	if _, err := s.Leggi(ctx, bruno, c.ID); !errors.Is(err, ErrNonTrovato) {
		t.Errorf("un contenuto rifiutato è visibile agli altri: %v", err)
	}
	c, err = s.RichiediPubblicazione(ctx, anna, c.ID)
	if err != nil || c.Stato != StatoInAttesa || c.NotaRevisione != nil {
		t.Errorf("nuova richiesta dopo il rifiuto: %+v, %v", c, err)
	}
}

func TestElenca_Ambiti(t *testing.T) {
	s, _ := nuovo(t)
	ctx := context.Background()
	privatoAnna := crea(t, s, anna, "Privato di Anna")
	pubblicoAnna := crea(t, s, anna, "Pubblico di Anna")
	s.RichiediPubblicazione(ctx, anna, pubblicoAnna.ID)
	s.Decidi(ctx, admin, pubblicoAnna.ID, Decisione{Esito: EsitoApprovato})
	attesaBruno := crea(t, s, bruno, "In attesa di Bruno")
	s.RichiediPubblicazione(ctx, bruno, attesaBruno.ID)

	nomi := func(chi Chiamante, ambito string) []string {
		e, err := s.Elenca(ctx, chi, Filtri{Ambito: ambito})
		if err != nil {
			t.Fatalf("Elenca %s: %v", ambito, err)
		}
		var out []string
		for _, c := range e.Contenuti {
			out = append(out, c.Nome)
		}
		sort.Strings(out)
		return out
	}
	uguali := func(a, b []string) bool { return strings.Join(a, "|") == strings.Join(b, "|") }
	if got := nomi(anna, ""); !uguali(got, []string{"Privato di Anna", "Pubblico di Anna"}) {
		t.Errorf("anna, tutti: %v", got)
	}
	if got := nomi(bruno, ""); !uguali(got, []string{"In attesa di Bruno", "Pubblico di Anna"}) {
		t.Errorf("bruno, tutti: %v", got)
	}
	if got := nomi(bruno, AmbitoMiei); !uguali(got, []string{"In attesa di Bruno"}) {
		t.Errorf("bruno, miei: %v", got)
	}
	if got := nomi(bruno, AmbitoPubblici); !uguali(got, []string{"Pubblico di Anna"}) {
		t.Errorf("bruno, pubblici: %v", got)
	}
	if got := nomi(admin, AmbitoInAttesa); !uguali(got, []string{"In attesa di Bruno"}) {
		t.Errorf("admin, in attesa: %v", got)
	}
	if _, err := s.Elenca(ctx, anna, Filtri{Ambito: AmbitoInAttesa}); !errors.Is(err, ErrVietato) {
		t.Errorf("la coda di approvazione è aperta a tutti: %v", err)
	}
	var er *ErrRichiesta
	if _, err := s.Elenca(ctx, anna, Filtri{Ambito: "altro"}); !errors.As(err, &er) {
		t.Errorf("ambito sconosciuto accettato: %v", err)
	}
	if _, err := s.Elenca(ctx, anna, Filtri{Ruolo: "mostro"}); !errors.As(err, &er) {
		t.Errorf("ruolo sconosciuto accettato: %v", err)
	}
	if _, err := s.Elenca(ctx, anna, Filtri{Ruolo: "png"}); err != nil {
		t.Errorf("ruolo png rifiutato: %v", err)
	}
	_ = privatoAnna
}

func TestElimina_ECreaNonValido(t *testing.T) {
	s, repo := nuovo(t)
	ctx := context.Background()
	c := crea(t, s, anna, "Imboscata")
	if err := s.Elimina(ctx, bruno, c.ID); !errors.Is(err, ErrNonTrovato) {
		t.Errorf("un altro utente cancella un contenuto privato: %v", err)
	}
	if err := s.Elimina(ctx, admin, c.ID); err != nil || len(repo.voci) != 0 {
		t.Errorf("l'amministratore non cancella: %v", err)
	}
	var er *ErrRichiesta
	casi := map[string]NuovoContenuto{
		"nome vuoto":        {Tipo: "incontro", Nome: "   ", Dati: dati},
		"nome troppo lungo": {Tipo: "incontro", Nome: strings.Repeat("a", MaxNome+1), Dati: dati},
		"tipo sconosciuto":  {Tipo: "astronave", Nome: "X", Dati: dati},
		"dati mancanti":     {Tipo: "incontro", Nome: "X"},
		"dati non conformi": {Tipo: "incontro", Nome: "X", Dati: json.RawMessage(`{"altro":1}`)},
	}
	for nome, req := range casi {
		if _, err := s.Crea(ctx, anna, req); !errors.As(err, &er) {
			t.Errorf("%s: errore = %v", nome, err)
		}
	}
}
