package deck

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"quintaedizione.api/internal/contenuti"
	"quintaedizione.api/internal/incantesimi"
)

// catalogoFinto: due classi (il mago ha trucchetti e slot fino al 2º al 3º
// livello, il paladino slot di 1º senza trucchetti), una sottoclasse del
// paladino e cinque incantesimi.
type catalogoFinto struct{}

var incantesimiFinti = []IncantesimoCatalogo{
	{ID: "dardo", Nome: "Dardo", Livello: 0, ScuolaDiMagia: "Invocazione", Documentazione: "DND 2024", Classi: []string{"mago"}},
	{ID: "scudo", Nome: "Scudo", Livello: 1, ScuolaDiMagia: "Abiurazione", Documentazione: "DND 2024", Classi: []string{"mago"}},
	{ID: "benedizione", Nome: "Benedizione", Livello: 1, ScuolaDiMagia: "Ammaliamento", Documentazione: "DND 2024", Classi: []string{"paladino"}},
	{ID: "palla", Nome: "Palla di fuoco", Livello: 3, ScuolaDiMagia: "Invocazione", Documentazione: "DND 2024", Classi: []string{"mago"}},
	{ID: "santuario", Nome: "Santuario", Livello: 1, ScuolaDiMagia: "Abiurazione", Documentazione: "DND 2024", Classi: []string{"chierico"}},
}

func (catalogoFinto) SlotClasse(_ context.Context, id string, livello int) (*SlotClasse, error) {
	switch id {
	case "mago":
		return &SlotClasse{Nome: "Mago", LivelloMassimo: (livello + 1) / 2, Trucchetti: true}, nil
	case "paladino":
		return &SlotClasse{Nome: "Paladino", LivelloMassimo: 1}, nil
	case "guerriero":
		return &SlotClasse{Nome: "Guerriero"}, nil
	}
	return nil, nil
}
func (catalogoFinto) Sottoclasse(_ context.Context, id string) (*Sottoclasse, error) {
	if id == "devozione" {
		return &Sottoclasse{Nome: "Giuramento di devozione", IDClasse: "paladino"}, nil
	}
	return nil, nil
}
func (catalogoFinto) IncantesimiDiClassi(_ context.Context, classi, _ []string) ([]IncantesimoCatalogo, error) {
	var out []IncantesimoCatalogo
	for _, i := range incantesimiFinti {
		for _, c := range classi {
			if i.Classi[0] == c {
				out = append(out, i)
			}
		}
	}
	return out, nil
}
func (catalogoFinto) IncantesimiDiSottoclasse(_ context.Context, _ string, livello int) ([]string, error) {
	if livello >= 3 {
		return []string{"santuario", "benedizione"}, nil
	}
	return nil, nil
}
func (catalogoFinto) IncantesimiPerID(_ context.Context, ids []string) ([]IncantesimoCatalogo, error) {
	var out []IncantesimoCatalogo
	for _, i := range incantesimiFinti {
		for _, id := range ids {
			if i.ID == id {
				out = append(out, i)
			}
		}
	}
	return out, nil
}
func (catalogoFinto) NomiClassi(context.Context) (map[string]string, error) {
	return map[string]string{"mago": "Mago", "paladino": "Paladino", "chierico": "Chierico", "guerriero": "Guerriero"}, nil
}
func (catalogoFinto) GetByID(_ context.Context, id string) (*incantesimi.Incantesimo, error) {
	for _, i := range incantesimiFinti {
		if i.ID == id {
			return &incantesimi.Incantesimo{ID: i.ID, Nome: i.Nome, Livello: i.Livello, ScuolaDiMagia: i.ScuolaDiMagia,
				Descrizione: "Testo.", Classi: i.Classi, DocumentazioneRiferimento: i.Documentazione}, nil
		}
	}
	return nil, incantesimi.ErrIncantesimoNotFound
}

// archivioFinto: un incantesimo pubblico di un altro utente e uno privato di anna.
type archivioFinto struct{}

func contenutoFinto(id, nome, proprietario, stato string, livello int) contenuti.Contenuto {
	dati, _ := json.Marshal(map[string]interface{}{
		"nome": nome, "tipo-elemento": "incantesimo", "livello": livello, "scuola-di-magia": "Invocazione",
		"descrizione": "Testo dell'utente.", "classi": []string{"mago"},
	})
	return contenuti.Contenuto{ID: id, Tipo: TipoIncantesimo, Nome: nome, Stato: stato, Dati: dati, OwnerID: proprietario}
}

var contenutiFinti = []contenuti.Contenuto{
	contenutoFinto("cu-pubblico", "Lampo altrui", "bruno", contenuti.StatoPubblico, 1),
	contenutoFinto("cu-mio", "Scintilla mia", "anna", contenuti.StatoPrivato, 2),
	contenutoFinto("cu-alto", "Cataclisma mio", "anna", contenuti.StatoPrivato, 9),
}

func (archivioFinto) Leggi(_ context.Context, chi contenuti.Chiamante, id string) (contenuti.Contenuto, error) {
	for _, c := range contenutiFinti {
		if c.ID == id && (c.OwnerID == chi.OwnerID || c.Stato == contenuti.StatoPubblico) {
			c.Mio = c.OwnerID == chi.OwnerID
			return c, nil
		}
	}
	return contenuti.Contenuto{}, contenuti.ErrNonTrovato
}
func (archivioFinto) Elenca(_ context.Context, chi contenuti.Chiamante, f contenuti.Filtri) (contenuti.Elenco, error) {
	var out []contenuti.Contenuto
	for _, c := range contenutiFinti {
		mio := c.OwnerID == chi.OwnerID
		if (f.Ambito == contenuti.AmbitoMiei && mio) || (f.Ambito == contenuti.AmbitoPubblici && c.Stato == contenuti.StatoPubblico) {
			c.Mio = mio
			out = append(out, c)
		}
	}
	return contenuti.Elenco{NumeroDiElementi: len(out), Contenuti: out}, nil
}

var anna = contenuti.Chiamante{OwnerType: "utente", OwnerID: "anna"}

func servizio() Service { return NewService(catalogoFinto{}, catalogoFinto{}, archivioFinto{}) }

func nomi(d Disponibili) string {
	var out []string
	for _, i := range d.Incantesimi {
		out = append(out, i.Nome)
	}
	return strings.Join(out, ", ")
}

func TestDisponibili_RegolaDegliSlot(t *testing.T) {
	ctx := context.Background()
	casi := []struct {
		nome   string
		req    RichiestaDisponibili
		attesi string
	}{
		{"mago di 3º: trucchetti e fino al 2º livello",
			RichiestaDisponibili{Classi: []ClasseScelta{{IDClasse: "mago", Livello: 3}}}, "Dardo, Scudo"},
		{"mago di 5º: arriva al 3º livello",
			RichiestaDisponibili{Classi: []ClasseScelta{{IDClasse: "mago", Livello: 5}}}, "Dardo, Scudo, Palla di fuoco"},
		{"tutti i livelli: la lista per intero",
			RichiestaDisponibili{Classi: []ClasseScelta{{IDClasse: "mago", Livello: 1}}, TuttiILivelli: true}, "Dardo, Scudo, Palla di fuoco"},
		{"multiclasse: ogni classe con il proprio limite",
			RichiestaDisponibili{Classi: []ClasseScelta{{IDClasse: "mago", Livello: 1}, {IDClasse: "paladino", Livello: 9}}}, "Dardo, Benedizione, Scudo"},
		{"una classe senza incantesimi non ne aggiunge",
			RichiestaDisponibili{Classi: []ClasseScelta{{IDClasse: "guerriero", Livello: 20}}}, ""},
		{"sottoclasse: i sempre preparati entrano anche se fuori lista",
			RichiestaDisponibili{Classi: []ClasseScelta{{IDClasse: "paladino", Livello: 3, IDSottoclasse: "devozione"}}}, "Benedizione, Santuario"},
		{"sottoclasse sotto il livello che li concede",
			RichiestaDisponibili{Classi: []ClasseScelta{{IDClasse: "paladino", Livello: 2, IDSottoclasse: "devozione"}}}, "Benedizione"},
		{"contenuti degli utenti: pubblici e miei, con la stessa regola",
			RichiestaDisponibili{Classi: []ClasseScelta{{IDClasse: "mago", Livello: 3}}, ContenutiUtente: []string{"pubblici", "miei"}},
			"Dardo, Lampo altrui, Scudo, Scintilla mia"},
		{"solo i pubblici",
			RichiestaDisponibili{Classi: []ClasseScelta{{IDClasse: "mago", Livello: 3}}, ContenutiUtente: []string{"pubblici"}}, "Dardo, Lampo altrui, Scudo"},
	}
	for _, c := range casi {
		d, err := servizio().Disponibili(ctx, anna, c.req)
		if err != nil {
			t.Errorf("%s: %v", c.nome, err)
			continue
		}
		if nomi(d) != c.attesi {
			t.Errorf("%s: %q, attesi %q", c.nome, nomi(d), c.attesi)
		}
	}
}

func TestDisponibili_OrigineEInclusi(t *testing.T) {
	d, err := servizio().Disponibili(context.Background(), anna, RichiestaDisponibili{
		Classi:  []ClasseScelta{{IDClasse: "paladino", Livello: 3, IDSottoclasse: "devozione"}},
		Includi: []string{"palla", "benedizione", "non-esiste", "cu-mio", "cu-di-nessuno"},
	})
	if err != nil {
		t.Fatal(err)
	}
	origini := map[string]string{}
	for _, i := range d.Incantesimi {
		origini[i.ID] = i.Origine
		if (i.ID == "benedizione" || i.ID == "santuario") != i.SemprePreparato {
			t.Errorf("%s: sempre-preparato = %v", i.ID, i.SemprePreparato)
		}
		if i.ID == "cu-mio" && (i.Mio == nil || !*i.Mio || i.Stato != contenuti.StatoPrivato || i.DocumentazioneRiferimento != "Contenuto utente") {
			t.Errorf("contenuto incluso: %+v", i)
		}
	}
	attese := map[string]string{"benedizione": OrigineSottoclasse, "santuario": OrigineSottoclasse, "palla": OrigineIncluso, "cu-mio": OrigineIncluso}
	for id, o := range attese {
		if origini[id] != o {
			t.Errorf("origine di %s = %q, attesa %q", id, origini[id], o)
		}
	}
	if len(origini) != len(attese) {
		t.Errorf("incantesimi: %v", origini)
	}
	if strings.Join(d.NonTrovati, ",") != "cu-di-nessuno,non-esiste" {
		t.Errorf("non trovati = %v", d.NonTrovati)
	}
	c := d.Classi[0]
	if c.Nome != "Paladino" || c.NomeSottoclasse != "Giuramento di devozione" || c.Trucchetti || c.LivelloMassimoIncantesimi == nil || *c.LivelloMassimoIncantesimi != 1 {
		t.Errorf("classe riconosciuta: %+v", c)
	}
}

func TestDisponibili_RichiesteNonValide(t *testing.T) {
	casi := map[string]RichiestaDisponibili{
		"classe inesistente":         {Classi: []ClasseScelta{{IDClasse: "stregone", Livello: 1}}},
		"livello 0":                  {Classi: []ClasseScelta{{IDClasse: "mago", Livello: 0}}},
		"livello 21":                 {Classi: []ClasseScelta{{IDClasse: "mago", Livello: 21}}},
		"classe ripetuta":            {Classi: []ClasseScelta{{IDClasse: "mago", Livello: 1}, {IDClasse: "mago", Livello: 2}}},
		"sottoclasse inesistente":    {Classi: []ClasseScelta{{IDClasse: "mago", Livello: 3, IDSottoclasse: "boh"}}},
		"sottoclasse di altra":       {Classi: []ClasseScelta{{IDClasse: "mago", Livello: 3, IDSottoclasse: "devozione"}}},
		"troppe classi":              {Classi: make([]ClasseScelta, MaxClassi+1)},
		"contenuti-utente sbagliato": {ContenutiUtente: []string{"tutti"}},
	}
	var richiesta *ErrRichiesta
	for nome, req := range casi {
		if _, err := servizio().Disponibili(context.Background(), anna, req); !errors.As(err, &richiesta) {
			t.Errorf("%s: errore = %v", nome, err)
		}
	}
}

func TestCarte(t *testing.T) {
	ctx := context.Background()
	c, err := servizio().Carte(ctx, anna, RichiestaCarte{Incantesimi: []string{"palla", "cu-mio", "dardo", "cu-pubblico"}})
	if err != nil || !strings.HasPrefix(string(c.PDF), "%PDF") || len(c.Abbreviate) != 0 {
		t.Fatalf("carte: %d byte, abbreviate %v, %v", len(c.PDF), c.Abbreviate, err)
	}
	var richiesta *ErrRichiesta
	if _, err := servizio().Carte(ctx, anna, RichiestaCarte{}); !errors.As(err, &richiesta) {
		t.Errorf("elenco vuoto: %v", err)
	}
	bruno := contenuti.Chiamante{OwnerType: "utente", OwnerID: "bruno"}
	_, err = servizio().Carte(ctx, bruno, RichiestaCarte{Incantesimi: []string{"palla", "cu-mio", "non-esiste"}})
	if !errors.As(err, &richiesta) || !strings.Contains(err.Error(), "cu-mio") || !strings.Contains(err.Error(), "non-esiste") || strings.Contains(err.Error(), "palla") {
		t.Errorf("incantesimi non visibili o inesistenti: %v", err)
	}
	if _, err := servizio().Carte(ctx, anna, RichiestaCarte{Incantesimi: make([]string, MaxIncantesimi+1)}); !errors.As(err, &richiesta) {
		t.Errorf("troppi incantesimi: %v", err)
	}
}

func TestValidazioni(t *testing.T) {
	ctx := context.Background()
	trova := func(_ context.Context, id string) (*contenuti.Contenuto, error) {
		for _, c := range contenutiFinti {
			if c.ID == id {
				return &c, nil
			}
		}
		return nil, nil
	}
	deck := ValidaDeck(servizio(), catalogoFinto{}, trova)
	casiDeck := map[string]bool{ // dati → valido
		`{"incantesimi":["dardo","cu-mio"],"classi":[{"id-classe":"mago","livello":3}]}`: true,
		`{"incantesimi":["dardo"]}`:                                                 true,
		`{"incantesimi":["non-esiste"]}`:                                            false,
		`{"incantesimi":["cu-di-nessuno"]}`:                                         false,
		`{"incantesimi":["dardo"],"classi":[{"id-classe":"stregone","livello":3}]}`: false,
		`{"incantesimi":["dardo"],"classi":[{"id-classe":"mago","livello":3,"id-sotto-classe":"devozione"}]}`:     false,
		`{"incantesimi":["dardo"],"classi":[{"id-classe":"paladino","livello":3,"id-sotto-classe":"devozione"}]}`: true,
	}
	for dati, valido := range casiDeck {
		messaggio, err := deck(ctx, json.RawMessage(dati))
		if err != nil || (messaggio == "") != valido {
			t.Errorf("deck %s: messaggio %q, errore %v", dati, messaggio, err)
		}
	}
	incantesimo := ValidaIncantesimoUtente(catalogoFinto{}, nil)
	base := `"nome":"X","tipo-elemento":"incantesimo","livello":1,"scuola-di-magia":"Invocazione","tempo-di-lancio":"azione","gittata":{"distanza":"Tocco"},"componenti":["V"],"durata":"istantanea"`
	casiIncantesimo := map[string]bool{
		`{` + base + `,"descrizione":"Testo.","classi":["mago"]}`:                                              true,
		`{` + base + `,"descrizione":"Testo.","classi":["mago"],"sintesi":"Breve."}`:                           true,
		`{` + base + `,"descrizione":"Testo.","classi":["Mago"]}`:                                              false, // nome, non id
		`{` + base + `,"descrizione":"  ","classi":["mago"]}`:                                                  false,
		`{` + base + `,"descrizione":"Testo.","classi":["mago"],"id":"mio"}`:                                   false,
		`{` + base + `,"descrizione":"Testo.","classi":["mago"],"documentazione-di-riferimento":"DND 2024"}`:   false,
		`{` + base + `,"descrizione":"Testo.","classi":["mago"],"trucco":1}`:                                   false,
		strings.Replace(`{`+base+`,"descrizione":"Testo.","classi":["mago"]}`, `"incantesimo"`, `"azione"`, 1): false,
	}
	for dati, valido := range casiIncantesimo {
		messaggio, err := incantesimo(ctx, json.RawMessage(dati))
		if err != nil || (messaggio == "") != valido {
			t.Errorf("incantesimo %s: messaggio %q, errore %v", dati, messaggio, err)
		}
	}
}
