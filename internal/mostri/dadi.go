package mostri

import (
	"regexp"
	"strconv"
)

// DadiPuntiFerita: la formula dei punti ferita in forma strutturata, per
// tirarli (schema DadiPuntiFerita). La ricava l'API da punti-ferita-formula.
type DadiPuntiFerita struct {
	NumeroDiDadi int    `json:"numero-di-dadi"`
	TipoDiDado   string `json:"tipo-di-dado"`
	Bonus        int    `json:"bonus"`
}

// "7d10 + 14", "1d4 − 1" (il PDF usa il segno meno tipografico), "20d10"
var reFormulaDadi = regexp.MustCompile(`^\s*(\d+)\s*d\s*(\d+)\s*(?:([+\-−–])\s*(\d+))?\s*$`)

// i dadi dello schema TipiDiDado
var dadiAmmessi = map[string]bool{"d3": true, "d4": true, "d6": true, "d8": true, "d10": true, "d12": true, "d20": true, "d100": true}

// DadiDaFormula legge una formula a dadi; nil per le formule descrittive
// ("50 + 10 per ogni livello di incantesimo sopra il 5º").
func DadiDaFormula(formula string) *DadiPuntiFerita {
	m := reFormulaDadi.FindStringSubmatch(formula)
	if m == nil {
		return nil
	}
	n, _ := strconv.Atoi(m[1])
	tipo := "d" + m[2]
	if n < 1 || !dadiAmmessi[tipo] {
		return nil
	}
	d := &DadiPuntiFerita{NumeroDiDadi: n, TipoDiDado: tipo}
	if m[4] != "" {
		d.Bonus, _ = strconv.Atoi(m[4])
		if m[3] != "+" {
			d.Bonus = -d.Bonus
		}
	}
	return d
}

// dadiNelContenuto allinea dadi-punti-ferita alla formula di un mostro di un
// utente: il campo è sempre ricavato, mai quello inviato.
func dadiNelContenuto(mostro map[string]interface{}) {
	formula, _ := mostro["punti-ferita-formula"].(string)
	if d := DadiDaFormula(formula); d != nil {
		mostro["dadi-punti-ferita"] = d
	} else {
		delete(mostro, "dadi-punti-ferita")
	}
}
