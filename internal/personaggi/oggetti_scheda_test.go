package personaggi

import (
	"context"
	"strings"
	"testing"
)

// Gli oggetti nella scheda (1/12/2026): le cariche di un oggetto magico sono
// una risorsa; un effetto con tipo-azione e una cura diventano azioni
// dell'oggetto (privilegi d'origine Oggetto) e non entrano nei valori; la
// maestria dell'arma compare solo con la padronanza delle armi.
func TestOggetti_CaricheAzioniCureMaestria(t *testing.T) {
	cat := catalogoDiProva()
	cat["maestria/fendente"] = m{"nome": "Fendente", "descrizione": "Colpisci anche una creatura vicina."}
	cat["oggetto/spada-fiamma"] = m{"nome": "Spada di fiamma",
		"proprieta": m{"arma": m{"categoria": "Marziale", "tipo": "Melee", "id-maestria": "fendente",
			"danno": l(m{"numero-dadi": 1.0, "tipo-dado": "d8", "tipo-danno": "Tagliente"})}},
		"proprietà-magiche": m{"richiede-sintonia": false,
			"cariche": m{"valore-massimo": 3.0, "reset-alba": true},
			"effetti-magici": l(
				m{"effetto-magico-tipo": "Effetto", "tipo-azione": "Azione Bonus", "nome": "Lama fiammeggiante", "cariche-da-spendere": 1.0,
					"effetto-magico": m{"tipo-elemento": "effetto", "descrizione": "La lama prende fuoco: +1d6 danni da fuoco per 1 minuto.",
						"modificatori": l(m{"tipo-modificatore": "TipoModClasseArmatura", "tipo-modifica": "somma", "valore": 5.0})}},
				m{"effetto-magico-tipo": "Cura", "cariche-da-spendere": 2.0,
					"cura": m{"tipo-elemento": "cura", "nome": "Fiamma che guarisce", "tipo-di-azione": "Azione", "numero-di-dadi": 2.0, "tipo-di-dado": "d4", "bonus": 2.0}})}}

	calcola := func(padronanza bool) Scheda {
		t.Helper()
		// un catalogo nuovo a ogni chiamata, con le sole voci aggiunte qui
		c := catalogoDiProva()
		c["maestria/fendente"], c["oggetto/spada-fiamma"] = cat["maestria/fendente"], cat["oggetto/spada-fiamma"]
		if padronanza {
			livelli := c["classe/barbaro"]["proprietà-di-classe"].([]interface{})
			primo := livelli[0].(m)
			primo["tratti-di-classe"] = append(append([]interface{}{}, primo["tratti-di-classe"].([]interface{})...), m{"nome": "Padronanza d'armi", "descrizione": "x"})
		}
		p := personaggioDiProva()
		p.Equipaggiamento = []OggettoPosseduto{{IDOggetto: "spada-fiamma", Equipaggiato: true}}
		s, err := NewService(c).Calcola(context.Background(), p)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	s := calcola(true)
	var cariche *RisorsaScheda
	for i := range s.Risorse {
		if s.Risorse[i].Nome == "Cariche (Spada di fiamma)" {
			cariche = &s.Risorse[i]
		}
	}
	if cariche == nil || cariche.Massimo != 3 || cariche.Origine.Tipo != "Oggetto" {
		t.Errorf("cariche come risorsa: %+v", s.Risorse)
	}
	azioni := map[string]PrivilegioScheda{}
	for _, p := range s.Privilegi {
		if p.Origine.Tipo == "Oggetto" {
			azioni[p.Nome] = p
		}
	}
	if a := azioni["Lama fiammeggiante"]; a.TipoAzione != "Azione Bonus" || !strings.Contains(a.Descrizione, "(1 carica)") {
		t.Errorf("azione dell'oggetto: %+v", a)
	}
	if a := azioni["Fiamma che guarisce"]; a.TipoAzione != "Azione" || a.Descrizione != "Recupera 2d4 +2 PF (2 cariche)." {
		t.Errorf("cura dell'oggetto: %+v", a)
	}
	// l'effetto ad azione non entra nei valori: la CA resta senza il +5
	if strings.Contains(s.ClasseArmatura.Dettaglio, "+5") {
		t.Errorf("un effetto che si attiva con un'azione non è sempre attivo: %+v", s.ClasseArmatura)
	}
	var spada *AttaccoScheda
	for i := range s.Attacchi {
		if s.Attacchi[i].Nome == "Spada di fiamma" {
			spada = &s.Attacchi[i]
		}
	}
	if spada == nil || spada.Maestria == nil || spada.Maestria.Nome != "Fendente" || spada.Maestria.Descrizione == "" {
		t.Errorf("maestria con la padronanza delle armi: %+v", spada)
	}
	// senza la padronanza delle armi la maestria non c'è
	s = calcola(false)
	for _, a := range s.Attacchi {
		if a.Nome == "Spada di fiamma" && a.Maestria != nil {
			t.Errorf("maestria senza padronanza delle armi: %+v", a.Maestria)
		}
	}
}
