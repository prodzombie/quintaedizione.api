package tratto

import (
	"encoding/json"
	"strings"
	"testing"
)

// I campi dello swagger aggiunti il 5/12/2026 (bersaglio, innesco, attiva,
// valore-di-classe, tipo-modifica e valore dell'iniziativa, soggetto del
// critico, TipoModIncantesimo) e quelli che le strutture Go perdevano (azioni
// complete, tipo-di-azione delle cure) passano dal Tratto senza perdersi: i
// contenuti degli utenti arrivano al calcolo attraverso queste strutture.
func TestTratto_CampiNuoviNonSiPerdono(t *testing.T) {
	in := `{"id":"x","nome":"Prova",
	 "effetti":[{"tipo-elemento":"effetto","nome":"Aura",
	   "bersaglio":{"tipo":"Alleato","numero":3,"visibile":true,"sé-incluso":true,"gittata":{"valore":9,"unità-di-misura":"m"}},
	   "innesco":{"evento":"Soglia di punti ferita","soggetto":"Bersaglio","soglia-percentuale":50,"verso":"Pari o sotto"},
	   "attiva":["Scudo"],
	   "modificatori":[
	     {"tipo-modificatore":"TipoModIniziativa","iniziativa":0,"tipo-modifica":"scambio","valore":{"valore-di-classe":"Danni dell'Ira"}},
	     {"tipo-modificatore":"TipoModCritico","valore-minimo":19,"soggetto":"contro"},
	     {"tipo-modificatore":"TipoModIncantesimo","id-incantesimo":"passo-velato","tempo-di-lancio":"1 azione bonus","componenti-tolte":["V"]}]}],
	 "cure":[{"tipo-elemento":"cura","tipo-di-azione":"Azione Bonus","bersaglio":{"tipo":"Creatura"}}],
	 "azioni":[{"nome":"Grido","tipo-elemento":"azione","tipo-azione":"Azione Bonus","consumo-risorsa":{"nome-risorsa":"Ire","quantità":1},
	   "tiro":{"numero-dadi":1,"tipo-di-dado":"d4"},"bersaglio":{"tipo":"Nemico","numero":2}}],
	 "attacchi":[{"tipo-elemento":"attacco","tipo":"Melee","colpisce-automaticamente":false,"ha-portata":true,"bersaglio":{"tipo":"Creatura"}}]}`
	var tr Tratto
	if err := json.Unmarshal([]byte(in), &tr); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(tr)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, atteso := range []string{`"sé-incluso":true`, `"soglia-percentuale":50`, `"attiva":["Scudo"]`, `"tipo-modifica":"scambio"`,
		`"valore-di-classe":"Danni dell'Ira"`, `"soggetto":"contro"`, `"TipoModIncantesimo"`, `"componenti-tolte":["V"]`,
		`"tipo-di-azione":"Azione Bonus"`, `"tipo-azione":"Azione Bonus"`, `"nome-risorsa":"Ire"`, `"numero-dadi":1`, `"tipo":"Nemico"`} {
		if !strings.Contains(s, atteso) {
			t.Errorf("manca %s in %s", atteso, s)
		}
	}
}
