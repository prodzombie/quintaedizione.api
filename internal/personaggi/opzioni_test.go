package personaggi

import (
	"context"
	"testing"
)

// un gruppo di opzioni sul barbaro di prova: 1 opzione al 1º livello, 3 dal 2º
func catalogoConOpzioni() catalogoFinto {
	c := catalogoDiProva()
	c["classe/barbaro"]["opzioni-di-classe"] = l(m{
		"id": "barbaro-opzioni", "nome": "Opzioni di prova", "privilegio": "Prove",
		"numero-per-livello": l(m{"livello": 1.0, "numero": 1.0}, m{"livello": 2.0, "numero": 3.0}),
		"opzioni": l(
			m{"id": "o-patto", "nome": "Patto", "descrizione": "il patto"},
			m{"id": "o-lama", "nome": "Lama", "descrizione": "la lama", "livello-minimo": 5.0, "id-opzioni-richieste": l("o-patto")},
			m{"id": "o-alta", "nome": "Alta", "descrizione": "alta", "livello-minimo": 9.0},
			m{"id": "o-ripetuta", "nome": "Ripetuta", "descrizione": "più volte", "ripetibile": true}),
	})
	return c
}

func TestCalcola_OpzioniDiClasse(t *testing.T) {
	svc := NewService(catalogoConOpzioni())
	calcola := func(livello int, valori ...string) Scheda {
		t.Helper()
		p := personaggioDiProva()
		p.Classi[0].Livello = livello
		if valori != nil {
			p.Scelte = []RispostaScelta{{IDScelta: "barbaro-opzioni", Valori: valori}}
		}
		s, err := svc.Calcola(context.Background(), p)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	riga := func(s Scheda) *SceltaScheda {
		for i := range s.Scelte {
			if s.Scelte[i].IDScelta == "barbaro-opzioni" {
				return &s.Scelte[i]
			}
		}
		return nil
	}
	privilegio := func(s Scheda, nome string) bool {
		for _, p := range s.Privilegi {
			if p.Nome == nome && p.Origine.Tipo == "Classe" {
				return true
			}
		}
		return false
	}

	// quante ne spettano: una al 1º livello, tre dal 2º
	if r := riga(calcola(1)); r == nil || r.NumeroScelte != 1 || r.Categoria != CategoriaOpzioneDiClasse || len(r.Opzioni) != 4 || r.Tratto != "Prove" {
		t.Errorf("al 1º livello: %+v", r)
	}
	s := calcola(5, "Patto", "Lama", "Ripetuta")
	if r := riga(s); r == nil || r.NumeroScelte != 3 || len(r.Valori) != 3 {
		t.Fatalf("al 5º livello: %+v", r)
	}
	if !privilegio(s, "Lama") || !privilegio(s, "Patto") || avvisoCon(s, "scelte:") {
		t.Errorf("le opzioni scelte diventano privilegi, senza avvisi: %v", s.Avvisi)
	}
	// prerequisiti: livello della classe e opzione richiesta
	s = calcola(5, "Lama", "Alta", "Ripetuta")
	if !avvisoCon(s, "Alta richiede il 9º livello da Barbaro") || !avvisoCon(s, "Lama richiede anche Patto") {
		t.Errorf("prerequisiti: %v", s.Avvisi)
	}
	if r := riga(s); len(r.Valori) != 3 {
		t.Errorf("un prerequisito mancante è un avviso, la risposta resta: %+v", r)
	}
	// ripetibili e no; opzioni che non ci sono; troppe risposte
	s = calcola(5, "Ripetuta", "Ripetuta", "Patto")
	if r := riga(s); len(r.Valori) != 3 || avvisoCon(s, "scelte:") {
		t.Errorf("un'opzione ripetibile si prende due volte: %+v %v", r, s.Avvisi)
	}
	s = calcola(5, "Patto", "Patto", "Nessuna")
	if r := riga(s); len(r.Valori) != 1 || !avvisoCon(s, "Patto è indicata due volte") || !avvisoCon(s, `"Nessuna" non è tra le opzioni`) {
		t.Errorf("doppione e opzione inesistente: %+v %v", r, s.Avvisi)
	}
	s = calcola(1, "Patto", "Ripetuta")
	if r := riga(s); len(r.Valori) != 1 || !avvisoCon(s, "chiede 1 opzioni, ne sono indicate 2") {
		t.Errorf("troppe risposte: %+v %v", r, s.Avvisi)
	}
	// una classe senza opzioni non ha la scelta, e una risposta a quell'id è un avviso
	p := personaggioDiProva()
	p.Scelte = []RispostaScelta{{IDScelta: "barbaro-opzioni", Valori: []string{"Patto"}}}
	s, err := NewService(catalogoDiProva()).Calcola(context.Background(), p)
	if err != nil || riga(s) != nil || !avvisoCon(s, "non corrisponde a nessuna scelta") {
		t.Errorf("senza opzioni: %v %v", err, s.Avvisi)
	}
}
