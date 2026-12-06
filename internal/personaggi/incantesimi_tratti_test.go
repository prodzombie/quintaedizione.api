package personaggi

import (
	"context"
	"testing"
)

// Un privilegio che rende un incantesimo sempre preparato e lanciabile senza
// slot vale anche quando l'incantesimo è già nella sezione della classe
// (preparato dal giocatore, o tra gli incantesimi della sottoclasse): Marchio
// del cacciatore del ranger, Richiama drago della Stregoneria draconica.
func TestIncantesimiTratti_SenzaSlotSuIncantesimoGiaPreparato(t *testing.T) {
	cat := catalogoDiProva()
	tratto := m{"nome": "Dardo gratuito", "id": "mago-dardo-gratuito",
		"incantesimi": l(m{"nome": "Dardo", "id-incantesimo": "dardo", "consumo-risorsa": m{"nome-risorsa": "Dardo (senza slot)", "quantità": 1.0}}),
		"risorse":     l(m{"nome": "Dardo (senza slot)", "valore-massimo": 1.0, "reset-con-riposo-lungo": true})}
	righe := cat["classe/mago"]["proprietà-di-classe"].([]interface{})
	riga := righe[4].(m)
	riga["tratti-di-classe"] = l(tratto)

	calcola := func(preparati ...string) IncantesimoScheda {
		t.Helper()
		p := personaggioDiProva()
		p.Classi = []ClassePersonaggio{{IDClasse: "mago", Livello: 5, Incantesimi: preparati}}
		s, err := NewService(cat).Calcola(context.Background(), p)
		if err != nil {
			t.Fatal(err)
		}
		if s.Incantesimi == nil || len(s.Incantesimi.PerClasse) != 1 {
			t.Fatalf("sezioni degli incantesimi: %+v", s.Incantesimi)
		}
		var trovati []IncantesimoScheda
		for _, v := range s.Incantesimi.PerClasse[0].Elenco {
			if v.ID == "dardo" {
				trovati = append(trovati, v)
			}
		}
		if len(trovati) != 1 {
			t.Fatalf("Dardo deve comparire una volta sola: %+v", s.Incantesimi.PerClasse[0].Elenco)
		}
		return trovati[0]
	}

	// solo dal privilegio
	if v := calcola(); !v.SemprePreparato || v.SenzaSlot != "Dardo (senza slot)" || v.Fonte != "Dardo gratuito" {
		t.Errorf("dal privilegio: %+v", v)
	}
	// già preparato dal giocatore: resta una voce, con il lancio senza slot
	if v := calcola("dardo"); !v.SemprePreparato || v.SenzaSlot != "Dardo (senza slot)" || v.Fonte != "Dardo gratuito" {
		t.Errorf("già preparato: %+v", v)
	}
}
