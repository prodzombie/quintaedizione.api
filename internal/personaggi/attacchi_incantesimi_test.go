package personaggi

import (
	"encoding/json"
	"testing"
)

func docDa(t *testing.T, s string) doc {
	t.Helper()
	var d doc
	if err := json.Unmarshal([]byte(s), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

// I danni degli attacchi da incantesimo: il gruppo giusto (livello del
// personaggio per i trucchetti, slot dell'incantesimo per gli altri), il tiro
// salvezza, il colpo automatico ripetuto, il modificatore dell'incantatore.
func TestEffettoConDanni(t *testing.T) {
	trucchetto := docDa(t, `{"livello": 0, "effetto-incantesimo": [
	  {"slot-o-livello-incantesimo": {"indicatore": "livello personaggio", "valore": 1}, "effetti": [{"tipo-effetto-spell": "attacco",
	    "effetto-attacco": [{"numero-di-dadi": 1, "tipo-di-dado": "d8", "tipo-di-danno": [{"tipo-di-danno": "Freddo"}]}]}]},
	  {"slot-o-livello-incantesimo": {"indicatore": "livello personaggio", "valore": 5}, "effetti": [{"tipo-effetto-spell": "attacco",
	    "effetto-attacco": [{"numero-di-dadi": 2, "tipo-di-dado": "d8", "tipo-di-danno": [{"tipo-di-danno": "Freddo"}]}]}]},
	  {"slot-o-livello-incantesimo": {"indicatore": "livello personaggio", "valore": 11}, "effetti": [{"tipo-effetto-spell": "attacco",
	    "effetto-attacco": [{"numero-di-dadi": 3, "tipo-di-dado": "d8", "tipo-di-danno": [{"tipo-di-danno": "Freddo"}]}]}]}]}`)
	for _, caso := range []struct {
		livello int
		danno   string
	}{{1, "1d8 Freddo"}, {4, "1d8 Freddo"}, {5, "2d8 Freddo"}, {12, "3d8 Freddo"}} {
		e := effettoConDanni(trucchetto, caso.livello, 0)
		if e == nil || testoDanni(e.danni, nil) != caso.danno {
			t.Errorf("trucchetto al %dº livello: atteso %q", caso.livello, caso.danno)
		}
	}

	palla := docDa(t, `{"livello": 3, "effetto-incantesimo": [
	  {"slot-o-livello-incantesimo": {"indicatore": "slot incantesimo", "valore": 4}, "effetti": [{"tipo-effetto-spell": "tiro-salvezza", "tiro-salvezza": "Destrezza",
	    "danni-al-successo": "Metà", "fallimento": {"effetto": [{"numero-di-dadi": 9, "tipo-di-dado": "d6", "tipo-di-danno": [{"tipo-di-danno": "Fuoco"}]}]}}]},
	  {"slot-o-livello-incantesimo": {"indicatore": "slot incantesimo", "valore": 3}, "effetti": [{"tipo-effetto-spell": "tiro-salvezza", "tiro-salvezza": "Destrezza",
	    "danni-al-successo": "Metà", "fallimento": {"effetto": [{"numero-di-dadi": 8, "tipo-di-dado": "d6", "tipo-di-danno": [{"tipo-di-danno": "Fuoco"}]}]}}]}]}`)
	// con gli slot del patto di 4º livello (o più alti, senza un gruppo
	// apposta) la palla di fuoco fa i danni del gruppo più alto raggiunto
	if e := effettoConDanni(palla, 9, 4); e == nil || testoDanni(e.danni, nil) != "9d6 Fuoco" {
		t.Errorf("palla di fuoco con uno slot del patto di 4º: attesi 9d6, avuto %+v", e)
	}
	if e := effettoConDanni(palla, 11, 5); e == nil || testoDanni(e.danni, nil) != "9d6 Fuoco" {
		t.Errorf("palla di fuoco con uno slot di 5º (gruppi fino al 4º): attesi 9d6, avuto %+v", e)
	}
	e := effettoConDanni(palla, 5, 0)
	if e == nil || e.tsCaratteristica != "Destrezza" || e.alSuccesso != "Metà" || testoDanni(e.danni, nil) != "8d6 Fuoco" {
		t.Errorf("palla di fuoco: atteso TS Destrezza, metà, 8d6 Fuoco dallo slot di 3º; avuto %+v", e)
	}

	dardo := docDa(t, `{"livello": 1, "effetto-incantesimo": [
	  {"slot-o-livello-incantesimo": {"indicatore": "slot incantesimo", "valore": 1}, "ripetizione-effetto": 3, "effetti": [{"tipo-effetto-spell": "attacco",
	    "colpisce-automaticamente": true, "effetto-attacco": [{"numero-di-dadi": 1, "tipo-di-dado": "d4", "bonus": 1, "tipo-di-danno": [{"tipo-di-danno": "Forza"}]}]}]}]}`)
	e = effettoConDanni(dardo, 1, 0)
	cd := 13
	a := attaccoDaEffetto("Dardo incantato", "Incantesimo", "Mago", 1, "36 m", "slot di 1º livello", e, nil, &cd, nil, "")
	if a.Bonus != nil || a.TiroSalvezza != nil || a.Danno != "1d4 +1 Forza" || a.Note != "colpisce automaticamente; 3 volte (dardi o raggi, anche su bersagli diversi)" {
		t.Errorf("dardo incantato: %+v", a)
	}

	cura := docDa(t, `{"livello": 1, "effetto-incantesimo": [{"slot-o-livello-incantesimo": {"indicatore": "slot incantesimo", "valore": 1},
	  "effetti": [{"tipo-effetto-spell": "cura"}]}]}`)
	if effettoConDanni(cura, 1, 0) != nil {
		t.Error("una cura non è un attacco")
	}

	// danni extra a dadi (Colpi radiosi, armi magiche): testo e ambito
	c := &calcolo{bonus: 4}
	radiosi := docDa(t, `{"tipo-modificatore": "TipoModDanno", "valore": {"numero-di-dadi": 1, "tipo-di-dado": "d8"},
	  "tipo-di-danno": [{"categoria": "Danno", "tipo-di-danno": "Radioso"}], "si-applica-a": "Melee"}`)
	if !c.applica(radiosi, nil) || len(c.danniExtra) != 1 || c.danniExtra[0].testo != "1d8 Radioso" {
		t.Fatalf("Colpi radiosi: %+v", c.danniExtra)
	}
	senzArmi := docDa(t, `{"tipo-modificatore": "TipoModDanno", "valore": {"numero-di-dadi": 1, "tipo-di-dado": "d8"},
	  "tipo-di-danno": [{"categoria": "Danno", "tipo-di-danno": "Radioso"}], "si-applica-a": "Colpo senz'armi"}`)
	c.applica(senzArmi, nil)
	if got := c.danniExtraPer("Forza", "Arma", "Melee"); len(got) != 1 {
		t.Errorf("arma da mischia: un solo 1d8 radioso, avuti %v", got)
	}
	if got := c.danniExtraPer("Destrezza", "Arma", "Distanza"); len(got) != 0 {
		t.Errorf("arma a distanza: nessun danno extra, avuti %v", got)
	}
	if got := c.danniExtraPer("Forza", "Colpo senz'armi"); len(got) != 1 {
		t.Errorf("colpo senz'armi: un solo 1d8 radioso, avuti %v", got)
	}
	arma := &armaInUso{}
	fuoco := docDa(t, `{"tipo-modificatore": "TipoModDanno", "valore": {"numero-di-dadi": 2, "tipo-di-dado": "d6"}, "tipo-di-danno": ["Fuoco"]}`)
	if !c.applica(fuoco, arma) || len(arma.danniExtra) != 1 || arma.danniExtra[0] != "2d6 Fuoco" {
		t.Errorf("dadi in più di un'arma magica: %v", arma.danniExtra)
	}

	mod := 3
	conMod := docDa(t, `{"d": [{"numero-di-dadi": 1, "tipo-di-dado": "d6", "caratteristica-associata": "Incantatore", "tipo-di-danno": [{"tipo-di-danno": "Radioso"}, {"tipo-di-danno": "Necrotico"}]}]}`)
	if got := testoDanni(elenco(conMod, "d"), &mod); got != "1d6 +3 Radioso o Necrotico" {
		t.Errorf("danni con il modificatore dell'incantatore: %q", got)
	}
}
