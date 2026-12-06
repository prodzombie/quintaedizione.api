package personaggi

import "testing"

// Un effetto con più modificatori che la scheda non somma (Astuzia gnomesca:
// vantaggio ai tiri salvezza su Intelligenza, Saggezza e Carisma) dà una sola
// riga tra gli altri effetti, non una per modificatore.
func TestAltriEffetti_UnaRigaPerEffetto(t *testing.T) {
	c := nuovoCalcolo(Personaggio{})
	gnomo := fonte{tipo: "Specie", id: "gnomo", nome: "Gnomo"}
	frase := "Dispone di vantaggio ai tiri salvezza su Intelligenza, Saggezza e Carisma."
	mod := func(car string) doc {
		return doc{"tipo-modificatore": "TipoModVantaggioSvantaggio", "vantaggio-svantaggio": "Vantaggio", "si-applica-a": []interface{}{"tiro salvezza"}, "caratteristica": car}
	}
	effetto := doc{"tipo-elemento": "effetto", "descrizione": frase,
		"modificatori": []interface{}{mod("Intelligenza"), mod("Saggezza"), mod("Carisma")}}
	c.applicaEffetti(gnomo, []doc{effetto}, "", nil)
	if n := len(c.scheda.AltriEffetti); n != 1 || c.scheda.AltriEffetti[0].Descrizione != frase {
		t.Fatalf("altri effetti: %d righe %+v", n, c.scheda.AltriEffetti)
	}
	// i modificatori restano contati uno per uno
	if c.scheda.Copertura.ModificatoriSoloLetti != 3 {
		t.Errorf("modificatori solo letti: %d", c.scheda.Copertura.ModificatoriSoloLetti)
	}
	// la stessa frase da un'altra origine resta: dice da dove viene
	c.applicaEffetti(fonte{tipo: "Talento", id: "x", nome: "Talento X"}, []doc{effetto}, "", nil)
	if n := len(c.scheda.AltriEffetti); n != 2 {
		t.Errorf("con due origini: %d righe", n)
	}
}
