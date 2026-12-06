package personaggi

import "testing"

// Il massimo di una risorsa dalla formula del catalogo (esito 89): prima
// valeva solo valore-massimo, e «Integrità del corpo» con Saggezza 8 aveva 0 usi.
func TestMassimoDaFormula(t *testing.T) {
	p := Personaggio{Classi: []ClassePersonaggio{{IDClasse: "monaco", Livello: 13}},
		Punteggi: Punteggi{Metodo: "libero", Forza: 10, Destrezza: 16, Costituzione: 12, Intelligenza: 10, Saggezza: 8, Carisma: 14}}
	c := nuovoCalcolo(p)
	c.bonus = 5
	f := fonte{tipo: "Classe", idClasse: "monaco"}
	casi := []struct {
		nome    string
		formula doc
		atteso  int
	}{
		{"Saggezza 8 con minimo 1", doc{"caratteristica": "Saggezza", "minimo": 1.0}, 1},
		{"Carisma 14", doc{"caratteristica": "Carisma", "minimo": 1.0}, 2},
		{"bonus di competenza", doc{"bonus-competenza": true}, 5},
		{"scalatura al 13º di classe", doc{"valore-fisso": 1.0, "livello-riferimento": "classe",
			"scalatura": []interface{}{doc{"livello": 13.0, "valore-fisso": 2.0}, doc{"livello": 17.0, "valore-fisso": 3.0}}}, 2},
		{"5 × livello di classe", doc{"moltiplicatore-livello": 5.0, "livello-riferimento": "classe"}, 65},
	}
	for _, k := range casi {
		v, ok := c.massimoDaFormula(k.formula, f)
		if !ok || v != k.atteso {
			t.Errorf("%s: %d (%v), atteso %d", k.nome, v, ok, k.atteso)
		}
	}
	if _, ok := c.massimoDaFormula(doc{"descrizione": "a discrezione del master"}, f); ok {
		t.Error("una formula solo descrittiva non dà un numero")
	}
}
