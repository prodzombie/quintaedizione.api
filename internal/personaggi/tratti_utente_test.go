package personaggi

import (
	"context"
	"strings"
	"testing"
)

// Gli effetti che una specie creata nello Studio può dare (1/12/2026):
// un'armatura naturale che vale anche con un'armatura indossata se dà di più
// («Armatura naturale: 12 + Costituzione»), e la competenza in una singola
// arma o nelle armi da guerra.
func TestTratti_ArmaturaNaturaleECompetenzaArma(t *testing.T) {
	cat := catalogoDiProva()
	righe := cat["classe/mago"]["proprietà-di-classe"].([]interface{})
	primo := righe[0].(m)
	primo["tratti-di-classe"] = append(primo["tratti-di-classe"].([]interface{}),
		m{"nome": "Armatura naturale", "effetti": l(m{"modificatori": l(
			m{"tipo-modificatore": "TipoModClasseArmaturaBase", "valore-base": 17.0, "caratteristiche": l("Costituzione"), "anche-con-armatura": true})})},
		m{"nome": "Addestramento", "effetti": l(m{"modificatori": l(
			m{"tipo-modificatore": "TipoModCompetenzaArma", "id-arma": "ascia", "competenza": "Competenza"})})})
	calcola := func(equip ...OggettoPosseduto) Scheda {
		t.Helper()
		p := personaggioDiProva()
		p.Classi = []ClassePersonaggio{{IDClasse: "mago", Livello: 1}}
		p.Equipaggiamento = equip
		s, err := NewService(cat).Calcola(context.Background(), p)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	// Costituzione 13: 17 + 1 = 18 senza armatura
	if s := calcola(); s.ClasseArmatura.Valore != 18 {
		t.Errorf("senza armatura: %+v", s.ClasseArmatura)
	}
	// con le piastre (18) vale la migliore: 18 contro 18, resta l'armatura; con
	// Costituzione più alta l'armatura naturale vince anche indossandola
	p := personaggioDiProva()
	p.Classi = []ClassePersonaggio{{IDClasse: "mago", Livello: 1}}
	// serie standard: Forza e Costituzione scambiate, Costituzione 15 (+2) → 19
	p.Punteggi.Forza, p.Punteggi.Costituzione = 13, 15
	p.Equipaggiamento = []OggettoPosseduto{{IDOggetto: "piastre", Equipaggiato: true}, {IDOggetto: "ascia", Equipaggiato: true}}
	s, err := NewService(cat).Calcola(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if s.ClasseArmatura.Valore != 19 || !strings.Contains(s.ClasseArmatura.Dettaglio, "migliore di Armatura a piastre") {
		t.Errorf("armatura naturale migliore delle piastre: %+v", s.ClasseArmatura)
	}
	// il mago non è competente con l'ascia bipenne (arma da guerra), il tratto sì
	var ascia *AttaccoScheda
	for i := range s.Attacchi {
		if s.Attacchi[i].Nome == "Ascia bipenne" {
			ascia = &s.Attacchi[i]
		}
	}
	if ascia == nil || !ascia.Competente || !strings.Contains(s.Competenze.Armi, "ascia (Mago)") {
		t.Errorf("competenza nell'ascia dal tratto: %+v, armi %q", ascia, s.Competenze.Armi)
	}
}
