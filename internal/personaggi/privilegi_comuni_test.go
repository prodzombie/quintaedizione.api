package personaggi

import (
	"context"
	"strings"
	"testing"
)

// Classe e sottoclasse con la stessa logica (richiesta dell'utente del
// 6/12/2026): la sottoclasse ha la sua tabella (valori e risorse scritti solo
// dove cambiano), le sue opzioni da scegliere (con la formula del numero e la
// sostituzione), e le opzioni scelte danno le parti strutturate di un tratto.
// Il caso è quello dell'utente: un barbaro cuoco con le ricette.

func catalogoCuoco() catalogoFinto {
	c := catalogoDiProva()
	c["sottoclasse/cuoco"] = m{"nome": "Cammino del cuoco", "id-classe-associata": "barbaro",
		"proprietà-di-sottoclasse": l(
			// i livelli in disordine: il calcolo li mette in ordine
			m{"livello-classe": 9.0, "tratti-di-classe": l(),
				"risorse-di-classe": l(m{"nome": "Porzioni", "valore-massimo": 2.0, "reset-con-riposo-breve": true}),
				"valori-di-classe":  l(m{"nome": "Ingredienti estraibili", "valore": 2.0})},
			m{"livello-classe": 3.0,
				"tratti-di-classe": l(m{"nome": "Ricette rinvigorenti", "descrizione": "cucina",
					// una risorsa del privilegio con il massimo da una colonna della
					// tabella della sottoclasse: i valori si leggono prima dei privilegi
					"risorse": l(m{"nome": "Ricette per riposo", "valore-massimo": 1.0, "reset-con-riposo-breve": true,
						"formula-valore-massimo": m{"valore-di-classe": "Ricette preparabili"}}),
					"prove": l(m{"nome": "Estrazione", "abilità": "Sopravvivenza", "descrizione-cd": "grado sfida / 2 + 12, per eccesso",
						"al-fallimento": "Gli ingredienti sono inutilizzabili."})}),
				"risorse-di-classe": l(m{"nome": "Porzioni", "valore-massimo": 1.0, "reset-con-riposo-breve": true}),
				"valori-di-classe":  l(m{"nome": "Ingredienti estraibili", "valore": 1.0}, m{"nome": "Ricette preparabili", "valore": 1.0})},
			m{"livello-classe": 12.0, "tratti-di-classe": l(),
				"valori-di-classe": l(m{"nome": "Ricette preparabili", "valore": 2.0})}),
		"opzioni-di-sottoclasse": l(m{"id": "cuoco-ricette", "nome": "Libro delle ricette", "privilegio": "Ricette rinvigorenti",
			"formula-numero": m{"bonus-competenza": true},
			"sostituzione":   m{"quando": "Riposo lungo", "quante": 1.0},
			"opzioni": l(
				m{"id": "stufato", "nome": "Stufato di non morto", "descrizione": "un'ora di resistenza",
					"effetti": l(m{"descrizione": "resistenza", "modificatori": l(m{"tipo-modificatore": "TipoModDifesa", "tipo": "Resistenza", "difesa": m{"tipo-di-danno": "Necrotico"}})}),
					"cure":        l(m{"tipo-elemento": "cura", "valore": m{"bonus-competenza": true}, "punti-ferita-temporanei": true}),
					"prove":       l(m{"nome": "Preparazione", "abilità": "Atletica", "cd": 12.0, "al-fallimento": "L'ingrediente diventa inutilizzabile."}, m{"nome": "Cottura", "abilità": "Percezione", "cd": 14.0}),
					"ingredienti": l(m{"nome": "Parti di non morto", "tipo-creatura": "Non morto", "quantita": 1.0, "giorni-di-conservazione": 3.0})},
				m{"id": "arrosto", "nome": "Arrosto di bestia", "descrizione": "velocità"},
				m{"id": "zuppa", "nome": "Zuppa di drago", "descrizione": "fuoco"},
				m{"id": "torta", "nome": "Torta di melma", "descrizione": "melma"})}),
	}
	return c
}

func TestCalcola_SottoclasseComeClasse(t *testing.T) {
	svc := NewService(catalogoCuoco())
	calcola := func(livello int, ricette ...string) Scheda {
		t.Helper()
		p := personaggioDiProva()
		p.Classi[0].Livello = livello
		p.Classi[0].IDSottoclasse = "cuoco"
		if ricette != nil {
			p.Scelte = []RispostaScelta{{IDScelta: "cuoco-ricette", Valori: ricette}}
		}
		s, err := svc.Calcola(context.Background(), p)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	valore := func(s Scheda, nome string) string {
		for _, v := range s.Valori {
			if v.Nome == nome {
				return v.Valore
			}
		}
		return ""
	}
	risorsa := func(s Scheda, nome string) *RisorsaScheda {
		for i := range s.Risorse {
			if s.Risorse[i].Nome == nome {
				return &s.Risorse[i]
			}
		}
		return nil
	}
	privilegio := func(s Scheda, nome string) *PrivilegioScheda {
		for i := range s.Privilegi {
			if s.Privilegi[i].Nome == nome {
				return &s.Privilegi[i]
			}
		}
		return nil
	}

	// la tabella della sottoclasse: per ogni nome la riga del livello più alto raggiunto
	s := calcola(10)
	if valore(s, "Ingredienti estraibili") != "2" || valore(s, "Ricette preparabili") != "1" {
		t.Errorf("valori al 10º: %+v", s.Valori)
	}
	if r := risorsa(s, "Porzioni"); r == nil || r.Massimo != 2 || r.Recupero != "riposo breve" || r.Origine.Tipo != "Sottoclasse" {
		t.Errorf("porzioni al 10º: %+v", r)
	}
	// la risorsa del privilegio legge la colonna della sottoclasse (valori prima dei privilegi)
	if r := risorsa(s, "Ricette per riposo"); r == nil || r.Massimo != 1 {
		t.Errorf("ricette per riposo al 10º: %+v", r)
	}
	if r := risorsa(calcola(12), "Ricette per riposo"); r == nil || r.Massimo != 2 {
		t.Errorf("ricette per riposo al 12º: %+v", r)
	}
	s = calcola(4)
	if valore(s, "Ingredienti estraibili") != "1" || risorsa(s, "Porzioni").Massimo != 1 {
		t.Errorf("tabella al 4º: %+v %+v", s.Valori, s.Risorse)
	}
	// le prove del privilegio, in parole
	if p := privilegio(s, "Ricette rinvigorenti"); p == nil || len(p.Requisiti) != 1 ||
		p.Requisiti[0] != "Estrazione: prova di Sopravvivenza CD grado sfida / 2 + 12, per eccesso; se fallisce, gli ingredienti sono inutilizzabili." {
		t.Errorf("requisiti del privilegio: %+v", p)
	}

	// le opzioni della sottoclasse: quante pari al bonus di competenza, con la sostituzione
	s = calcola(5, "Stufato di non morto", "Arrosto di bestia", "Zuppa di drago")
	var riga *SceltaScheda
	for i := range s.Scelte {
		if s.Scelte[i].IDScelta == "cuoco-ricette" {
			riga = &s.Scelte[i]
		}
	}
	if riga == nil || riga.NumeroScelte != 3 || len(riga.Valori) != 3 || riga.Categoria != CategoriaOpzioneDiClasse ||
		riga.Origine.Tipo != "Sottoclasse" || riga.Sostituzione != "1 dopo un riposo lungo" || riga.Tratto != "Ricette rinvigorenti" {
		t.Fatalf("scelta delle ricette: %+v", riga)
	}
	// la ricetta scelta è un privilegio con le parti di un tratto
	p := privilegio(s, "Stufato di non morto")
	if p == nil || p.Origine.Tipo != "Sottoclasse" || len(p.Azioni) != 1 || p.Azioni[0].Testo != "Ottieni 3 PF temporanei." {
		t.Fatalf("lo stufato: %+v", p)
	}
	if len(p.Requisiti) != 3 || p.Requisiti[0] != "Ingredienti: Parti di non morto (di un Non morto; si conservano 3 giorni)" ||
		p.Requisiti[1] != "Preparazione: prova di Atletica CD 12; se fallisce, l'ingrediente diventa inutilizzabile." ||
		p.Requisiti[2] != "Cottura: prova di Percezione CD 14." {
		t.Errorf("requisiti dello stufato: %q", p.Requisiti)
	}
	resistenza := false
	for _, d := range s.Difese {
		resistenza = resistenza || strings.Contains(d.Descrizione, "Necrotico")
	}
	if !resistenza {
		t.Errorf("l'effetto della ricetta si applica: %+v", s.Difese)
	}
	if avvisoCon(s, "scelte:") {
		t.Errorf("avvisi: %v", s.Avvisi)
	}
	// una ricetta in più del bonus di competenza: un avviso
	s = calcola(4, "Stufato di non morto", "Arrosto di bestia", "Zuppa di drago")
	if !avvisoCon(s, "chiede 2 opzioni, ne sono indicate 3") {
		t.Errorf("troppe ricette: %v", s.Avvisi)
	}
}

// Le opzioni di una Scelta danno le stesse parti di un tratto: prima solo
// modificatori, effetti e incantesimi; ora anche cure, risorse e prove, e le
// cure si aggiungono a quelle del tratto invece di sostituirle.
func TestCalcola_OpzioneDiSceltaComeTratto(t *testing.T) {
	c := catalogoDiProva()
	livelli := c["classe/barbaro"]["proprietà-di-classe"].([]interface{})
	livelli[1].(m)["tratti-di-classe"] = l(m{"nome": "Scuola di cucina", "descrizione": "x",
		"cure":    l(m{"tipo-elemento": "cura", "nome": "Assaggio", "valore": m{"valore-fisso": 1.0}}),
		"risorse": l(m{"id": "r-mestoli", "nome": "Mestoli", "valore-massimo": 2.0, "reset-con-riposo-lungo": true}),
		"scelte": l(m{"id": "scuola", "numero-scelte": 1.0, "categoria": "Personalizzata", "opzioni": l(
			m{"nome": "Brodo", "cure": l(m{"tipo-elemento": "cura", "nome": "Brodo caldo", "valore": m{"valore-fisso": 4.0},
				"consumo-risorsa": m{"id-risorsa": "r-mestoli", "quantità": 1.0}}),
				"risorse": l(m{"nome": "Pentole", "valore-massimo": 1.0, "reset-con-riposo-breve": true}),
				"prove":   l(m{"abilità": "Sopravvivenza", "cd": 10.0})},
			m{"nome": "Grigliata"}),
		})})
	p := personaggioDiProva()
	p.Scelte = []RispostaScelta{{IDScelta: "scuola", Valori: []string{"Brodo"}}}
	s, err := NewService(c).Calcola(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	var pr *PrivilegioScheda
	for i := range s.Privilegi {
		if s.Privilegi[i].Nome == "Scuola di cucina" {
			pr = &s.Privilegi[i]
		}
	}
	if pr == nil || len(pr.Azioni) != 2 || pr.Azioni[0].Nome != "Assaggio" || pr.Azioni[1].Nome != "Brodo caldo" ||
		!strings.Contains(pr.Azioni[1].Testo, "1 Mestoli") {
		t.Fatalf("cure del tratto e dell'opzione: %+v", pr)
	}
	if len(pr.Requisiti) != 1 || pr.Requisiti[0] != "Prova di Sopravvivenza CD 10." {
		t.Errorf("prove dell'opzione: %q", pr.Requisiti)
	}
	pentole := false
	for _, r := range s.Risorse {
		pentole = pentole || (r.Nome == "Pentole" && r.Massimo == 1 && r.Recupero == "riposo breve")
	}
	if !pentole {
		t.Errorf("la risorsa dell'opzione: %+v", s.Risorse)
	}
}

// Le richieste del creatore di classi (6/12/2026): punti ferita della
// classe, caratteristica da incantatore a scelta, incantatore per un terzo.
func TestCalcola_PuntiFeritaCaratteristicaTerzo(t *testing.T) {
	c := catalogoDiProva()
	c["classe/barbaro"]["punti-ferita"] = m{"primo-livello": 15.0, "per-livello": 8.0}
	c["classe/mago"]["caratteristiche-da-incantatore"] = l("Intelligenza", "Saggezza")
	// un «cavaliere» per un terzo: la classe di prova del paladino con la progressione cambiata
	cav := m{}
	for k, v := range c["classe/paladino"] {
		cav[k] = v
	}
	cav["nome"], cav["progressione-incantesimi"] = "Cavaliere", "terzo"
	c["classe/cavaliere"] = cav
	svc := NewService(c)

	// barbaro 5, Costituzione 13 (+1): 15 + 4 × 8 + 5 × 1
	p := personaggioDiProva()
	s, err := svc.Calcola(context.Background(), p)
	if err != nil || s.PuntiFerita.Massimi != 15+32+5 {
		t.Errorf("punti ferita della classe: %v %+v", err, s.PuntiFerita)
	}

	// mago con la caratteristica a scelta: senza risposta Intelligenza, con la risposta Saggezza
	p = personaggioDiProva()
	p.Classi = []ClassePersonaggio{{IDClasse: "mago", Livello: 3}}
	s, _ = svc.Calcola(context.Background(), p)
	var riga *SceltaScheda
	for i := range s.Scelte {
		if s.Scelte[i].IDScelta == "mago-caratteristica-da-incantatore" {
			riga = &s.Scelte[i]
		}
	}
	if riga == nil || riga.Categoria != CategoriaCaratteristicaIncantatore || len(riga.Opzioni) != 2 || s.Incantesimi.PerClasse[0].Caratteristica != "Intelligenza" {
		t.Fatalf("scelta della caratteristica: %+v %+v", riga, s.Incantesimi)
	}
	p.Scelte = []RispostaScelta{{IDScelta: "mago-caratteristica-da-incantatore", Valori: []string{"Saggezza"}}}
	s, _ = svc.Calcola(context.Background(), p)
	// Saggezza 12 (+1), bonus +2: CD 11
	if sez := s.Incantesimi.PerClasse[0]; sez.Caratteristica != "Saggezza" || *sez.ClasseDifficolta != 11 {
		t.Errorf("con Saggezza: %+v", sez)
	}
	p.Scelte = []RispostaScelta{{IDScelta: "mago-caratteristica-da-incantatore", Valori: []string{"Carisma"}}}
	if s, _ = svc.Calcola(context.Background(), p); !avvisoCon(s, `"Carisma" non è tra le caratteristiche da incantatore`) || s.Incantesimi.PerClasse[0].Caratteristica != "Intelligenza" {
		t.Errorf("una caratteristica non proposta: %v", s.Avvisi)
	}

	// mago 3 per intero + cavaliere 7 per un terzo (2) = 5: riga 5 della tabella
	p = personaggioDiProva()
	p.Classi = []ClassePersonaggio{{IDClasse: "mago", Livello: 3}, {IDClasse: "cavaliere", Livello: 7}}
	if s, err = svc.Calcola(context.Background(), p); err != nil || s.Incantesimi.LivelloDaIncantatore != 5 {
		t.Errorf("incantatore per un terzo: %v %+v", err, s.Incantesimi)
	}
}

func TestTestoSostituzioneEIngrediente(t *testing.T) {
	if v := testoSostituzione(m{"quando": "Nuovo livello"}); v != "tutte a ogni nuovo livello" {
		t.Errorf("sostituzione: %q", v)
	}
	if v := testoSostituzione(m{"quando": "boh"}); v != "" {
		t.Errorf("sostituzione sconosciuta: %q", v)
	}
	if v := testoIngrediente(m{"id-mostro": "ghoul-dnd-2024", "quantita": 2.0}); v != "2 × ghoul" {
		t.Errorf("ingrediente da id: %q", v)
	}
	if v := testoIngrediente(m{"tipo-creatura": "Drago", "giorni-di-conservazione": 1.0}); v != "Drago (si conserva 1 giorno)" {
		t.Errorf("ingrediente da tipo: %q", v)
	}
}
