package mostri

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"quintaedizione.api/internal/common"
)

const (
	idSenzaNome    = "senza-nome"
	prefissoAtk    = "atk-"
	prefissoAzione = "azione-"
	prefissoTratto = "tratto-"
	prefissoRis    = "risorsa-"
)

func chiaveNome(nome string) string {
	return strings.ToLower(strings.TrimSpace(nome))
}

func voci(v interface{}) []map[string]interface{} {
	elenco, _ := v.([]interface{})
	out := make([]map[string]interface{}, 0, len(elenco))
	for _, e := range elenco {
		if voce, ok := e.(map[string]interface{}); ok {
			out = append(out, voce)
		}
	}
	return out
}

// AssegnaIdentificativi dà a un mostro creato da un utente gli identificativi
// interni che nel catalogo genera la pipeline, e risolve i riferimenti che li
// usano. Gli id si ricavano sempre dai nomi (atk-morso, azione-multiattacco,
// tratto-anfibio, risorsa-soffio; -2, -3 per i nomi ripetuti) e valgono
// dentro il mostro: un id già presente viene sostituito, così non può restare
// disallineato dal nome. In ogni tratto id-dettaglio-sorgente diventa l'id
// del contenuto.
//
// I riferimenti: consumo-risorsa (per nome-risorsa), le voci del multiattacco
// (per nome, tra gli attacchi e poi tra le azioni), id-fonte degli
// incantesimi. Dove il nome non corrisponde a niente vale l'id che la voce
// aveva prima, se portava a una voce del mostro; altrimenti il riferimento
// resta per nome, senza id. Un riferimento che non ha un nome accanto e il
// cui id non porta a una voce del mostro resta com'è.
//
// Per un kaiju anche le aree vulnerabili (area-occhi) e i comportamenti
// (comportamento-furia), vedi assegnaIdentificativiKaiju.
func AssegnaIdentificativi() func(ctx context.Context, id string, dati json.RawMessage) (json.RawMessage, error) {
	return func(_ context.Context, id string, dati json.RawMessage) (json.RawMessage, error) {
		var mostro map[string]interface{}
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.UseNumber()
		if err := decoder.Decode(&mostro); err != nil {
			return nil, fmt.Errorf("mostri.AssegnaIdentificativi: %w", err)
		}
		base := assegnaIdentificativi(mostro, nil)
		assegnaIdentificativiKaiju(mostro)
		assegnaIdentificativiFasi(mostro, base)
		dadiNelContenuto(mostro)
		// come nel catalogo, ogni tratto indica il mostro che lo ha: qui il
		// contenuto stesso. Un mostro copiato dal catalogo continuava a
		// indicare quello dell'SRD (stessa regola di classi e sottoclassi).
		// Anche i tratti delle fasi.
		if id != "" {
			for _, t := range voci(mostro["tratti"]) {
				t["id-dettaglio-sorgente"] = id
			}
			for _, f := range voci(mostro["fasi"]) {
				for _, t := range voci(f["tratti"]) {
					t["id-dettaglio-sorgente"] = id
				}
			}
		}
		var out bytes.Buffer
		encoder := json.NewEncoder(&out)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(mostro); err != nil {
			return nil, fmt.Errorf("mostri.AssegnaIdentificativi: %w", err)
		}
		return json.RawMessage(bytes.TrimSpace(out.Bytes())), nil
	}
}

// riferimenti: id per nome di attacchi, azioni e risorse di un mostro (o di
// una sua fase), per risolvere consumi e multiattacchi
type riferimenti struct {
	attacchi, azioni, risorse map[string]string
}

// assegnaIdentificativi assegna gli id e risolve i riferimenti dentro
// mostro, che è il mostro o una sua fase; ereditati sono i riferimenti della
// fase 1, che valgono per ciò che la fase non ridefinisce (nil per il
// mostro). Le fasi (mostro["fasi"]) non si toccano: hanno il loro passaggio.
func assegnaIdentificativi(mostro map[string]interface{}, ereditati *riferimenti) *riferimenti {
	usati := map[string]bool{}
	precedenti := map[string]string{} // id che la voce aveva → id nuovo
	assegna := func(prefisso string, voce map[string]interface{}, perNome map[string]string) {
		nome, _ := voce["nome"].(string)
		base := common.SlugNome(nome)
		if base == "" {
			base = idSenzaNome
		}
		id := prefisso + base
		for n := 2; usati[id]; n++ {
			id = fmt.Sprintf("%s%s-%d", prefisso, base, n)
		}
		usati[id] = true
		if vecchio, _ := voce["id"].(string); vecchio != "" {
			precedenti[vecchio] = id
		}
		voce["id"] = id
		if chiave := chiaveNome(nome); chiave != "" && perNome != nil {
			if _, esiste := perNome[chiave]; !esiste {
				perNome[chiave] = id
			}
		}
	}

	attacchi, azioni, risorse := map[string]string{}, map[string]string{}, map[string]string{}
	for _, a := range voci(mostro["attacchi"]) {
		assegna(prefissoAtk, a, attacchi)
	}
	for _, a := range voci(mostro["azioni"]) {
		assegna(prefissoAzione, a, azioni)
	}
	for _, r := range voci(mostro["risorse"]) {
		assegna(prefissoRis, r, risorse)
	}
	for _, t := range voci(mostro["tratti"]) {
		assegna(prefissoTratto, t, nil)
		for _, r := range voci(t["risorse"]) {
			assegna(prefissoRis, r, risorse)
		}
	}
	// le azioni leggendarie che sono attacchi o azioni hanno un id come quelli
	// del mostro; le altre forme (effetto, cura, incantesimo) hanno il proprio
	if leggendarie, ok := mostro["azioni-leggendarie"].(map[string]interface{}); ok {
		for _, a := range voci(leggendarie["elenco-azioni"]) {
			switch a["tipo-elemento"] {
			case "attacco":
				assegna(prefissoAtk, a, nil)
			case "azione":
				assegna(prefissoAzione, a, nil)
			}
		}
	}

	// risolvi mette in voce[chiave] l'id trovato per nome, o quello a cui
	// portava l'id precedente; se nessuno dei due esiste, toglie l'id
	// perNome: prima le voci di questa fase, poi quelle ereditate dalla fase 1
	// (mappe nil per il mostro)
	if ereditati == nil {
		ereditati = &riferimenti{}
	}
	risolvi := func(voce map[string]interface{}, chiave, nome string, perNome ...map[string]string) {
		for _, m := range perNome {
			if id, ok := m[chiaveNome(nome)]; ok && nome != "" {
				voce[chiave] = id
				return
			}
		}
		if vecchio, _ := voce[chiave].(string); vecchio != "" {
			if id, ok := precedenti[vecchio]; ok {
				voce[chiave] = id
				return
			}
		}
		delete(voce, chiave)
	}

	var consumi func(n interface{})
	consumi = func(n interface{}) {
		switch v := n.(type) {
		case map[string]interface{}:
			if consumo, ok := v["consumo-risorsa"].(map[string]interface{}); ok {
				nome, _ := consumo["nome-risorsa"].(string)
				vecchio, _ := consumo["id-risorsa"].(string)
				// senza nome l'id è tutto ciò che il consumo dice: se non
				// porta a una risorsa del mostro resta com'è
				if _, noto := precedenti[vecchio]; nome != "" || noto {
					risolvi(consumo, "id-risorsa", nome, risorse, ereditati.risorse)
				}
			}
			for chiave, figlio := range v {
				// le fasi si risolvono a parte, con le loro voci
				if chiave == "fasi" {
					continue
				}
				consumi(figlio)
			}
		case []interface{}:
			for _, figlio := range v {
				consumi(figlio)
			}
		}
	}
	consumi(mostro)

	elemento := func(v interface{}) {
		if e, ok := v.(map[string]interface{}); ok {
			nome, _ := e["nome"].(string)
			risolvi(e, "id-attacco", nome, attacchi, azioni, ereditati.attacchi, ereditati.azioni)
		}
	}
	for _, a := range voci(mostro["azioni"]) {
		multi, ok := a["multiattacco"].(map[string]interface{})
		if !ok {
			continue
		}
		for _, c := range voci(multi["combinazioni"]) {
			for _, e := range voci(c["attacchi"]) {
				elemento(e)
			}
		}
		for _, s := range voci(multi["sostituzioni"]) {
			elemento(s["sostituto"])
		}
	}

	// id-fonte non ha un nome accanto: vale solo l'id precedente; un id che
	// non porta a una voce del mostro resta com'è
	for _, i := range voci(mostro["incantesimi"]) {
		if vecchio, _ := i["id-fonte"].(string); vecchio != "" {
			if id, ok := precedenti[vecchio]; ok {
				i["id-fonte"] = id
			}
		}
	}
	return &riferimenti{attacchi: attacchi, azioni: azioni, risorse: risorse}
}
