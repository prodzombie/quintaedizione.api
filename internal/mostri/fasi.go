package mostri

import (
	"fmt"
	"strings"

	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/common/effetti"
	"quintaedizione.api/internal/common/tratto"
)

// Fasi di un mostro (schema FaseMostro): il mostro com'è descritto è la fase
// 1; ogni fase successiva dice quando di solito comincia e i campi che
// cambiano. Un elenco indicato sostituisce per intero quello della fase 1, un
// campo non indicato resta quello della fase 1. Ogni fase ha i suoi punti
// ferita (tranne per un kaiju, che non ne ha): al tavolo il master passa a
// qualsiasi fase, e ognuna tiene la sua riserva.

// Inneschi di una fase (schema InnescoFaseMostro).
const (
	InnescoFasePFZero        = "pf-zero"
	InnescoFasePFSottoSoglia = "pf-sotto-soglia"
	InnescoFaseComportamento = "comportamento-kaiju"
	InnescoFaseSceltaMaster  = "scelta-master"

	prefissoFase = "fase-"
)

// FaseMostro rappresenta lo schema FaseMostro dello swagger.
type FaseMostro struct {
	ID                string             `json:"id,omitempty"`
	Nome              string             `json:"nome"`
	Descrizione       *string            `json:"descrizione,omitempty"`
	Innesco           InnescoFaseMostro  `json:"innesco"`
	ClasseArmatura    *int               `json:"classe-armatura,omitempty"`
	PuntiFerita       *int               `json:"punti-ferita,omitempty"`
	Velocità          []common.Velocita  `json:"velocità,omitempty"`
	Caratteristiche   []Caratteristica   `json:"caratteristiche,omitempty"`
	Resistenze        []DifesaRef        `json:"resistenze,omitempty"`
	Immunità          []DifesaRef        `json:"immunità,omitempty"`
	Vulnerabilità     []DifesaRef        `json:"vulnerabilità,omitempty"`
	Sensi             []Senso            `json:"sensi,omitempty"`
	Tratti            []tratto.Tratto    `json:"tratti,omitempty"`
	Attacchi          []effetti.Attacco  `json:"attacchi,omitempty"`
	Azioni            []Azione           `json:"azioni,omitempty"`
	Risorse           []common.Risorsa   `json:"risorse,omitempty"`
	AzioniLeggendarie *AzioniLeggendarie `json:"azioni-leggendarie,omitempty"`
}

// InnescoFaseMostro rappresenta lo schema InnescoFaseMostro dello swagger.
type InnescoFaseMostro struct {
	Tipo            string  `json:"tipo"`
	Soglia          *int    `json:"soglia,omitempty"`
	IDComportamento *string `json:"id-comportamento,omitempty"`
	Descrizione     *string `json:"descrizione,omitempty"`
}

// validaFasi controlla ciò che lo schema non può esprimere: nomi distinti,
// la soglia con pf-sotto-soglia (sotto i punti ferita della fase precedente),
// il comportamento con comportamento-kaiju (che deve essere un comportamento
// del kaiju, per id o per nome) e, per un kaiju, niente inneschi sui punti
// ferita, che il kaiju non ha.
func validaFasi(m Mostro) string {
	nomi := map[string]bool{}
	pfPrecedenti := m.PuntiFerita
	for i, f := range m.Fasi {
		posto := fmt.Sprintf("fasi: la fase %d", i+2)
		if strings.TrimSpace(f.Nome) == "" {
			return posto + " deve avere un nome"
		}
		posto = fmt.Sprintf("fasi: la fase %q", f.Nome)
		chiave := chiaveNome(f.Nome)
		if nomi[chiave] {
			return fmt.Sprintf("fasi: due fasi si chiamano %q", f.Nome)
		}
		nomi[chiave] = true
		// ogni fase ha i suoi punti ferita; un kaiju non ne ha
		if f.PuntiFerita == nil && m.Kaiju == nil {
			return posto + ": indica i punti ferita della fase"
		}
		if f.PuntiFerita != nil && *f.PuntiFerita < 1 {
			return posto + " deve avere almeno 1 punto ferita"
		}
		switch f.Innesco.Tipo {
		case InnescoFasePFZero, InnescoFaseSceltaMaster:
		case InnescoFasePFSottoSoglia:
			if f.Innesco.Soglia == nil || *f.Innesco.Soglia < 1 {
				return posto + " comincia sotto una soglia di punti ferita: indica la soglia (almeno 1)"
			}
			if pfPrecedenti != nil && *f.Innesco.Soglia >= *pfPrecedenti {
				return fmt.Sprintf("%s: la soglia (%d) deve stare sotto i punti ferita della fase precedente (%d)", posto, *f.Innesco.Soglia, *pfPrecedenti)
			}
		case InnescoFaseComportamento:
			if m.Kaiju == nil {
				return posto + " comincia con un comportamento da kaiju, ma il mostro non ha il blocco kaiju"
			}
			if f.Innesco.IDComportamento == nil || strings.TrimSpace(*f.Innesco.IDComportamento) == "" {
				return posto + " comincia con un comportamento del kaiju: indica quale"
			}
			if !haComportamento(m.Kaiju, *f.Innesco.IDComportamento) {
				return fmt.Sprintf("%s indica un comportamento che il kaiju non ha (%q)", posto, *f.Innesco.IDComportamento)
			}
		default:
			return fmt.Sprintf("%s ha un innesco sconosciuto (%q)", posto, f.Innesco.Tipo)
		}
		if m.Kaiju != nil && (f.Innesco.Tipo == InnescoFasePFZero || f.Innesco.Tipo == InnescoFasePFSottoSoglia) {
			return posto + ": un kaiju non ha punti ferita, la fase comincia con un suo comportamento (comportamento-kaiju) o a scelta del master"
		}
		if f.PuntiFerita != nil {
			pfPrecedenti = f.PuntiFerita
		}
	}
	return ""
}

// haComportamento dice se rif è l'id o il nome di un comportamento del kaiju
func haComportamento(k *Kaiju, rif string) bool {
	for _, c := range k.Comportamenti {
		if c.ID == rif || chiaveNome(c.Nome) == chiaveNome(rif) || prefissoComportamento+common.SlugNome(c.Nome) == rif {
			return true
		}
	}
	return false
}

// assegnaIdentificativiFasi ricava dai nomi gli id delle fasi (fase-forma-di-drago)
// e, dentro ogni fase, quelli di attacchi, azioni, tratti e risorse, con i
// riferimenti risolti prima tra le voci della fase e poi tra quelle della
// fase 1 (base). Il comportamento di un innesco comportamento-kaiju, dato per
// nome o per id, diventa l'id del comportamento.
func assegnaIdentificativiFasi(mostro map[string]interface{}, base *riferimenti) {
	comportamenti := map[string]string{} // nome o id → id
	if k, ok := mostro["kaiju"].(map[string]interface{}); ok {
		for _, c := range voci(k["comportamenti"]) {
			id, _ := c["id"].(string)
			nome, _ := c["nome"].(string)
			comportamenti[id] = id
			if chiave := chiaveNome(nome); chiave != "" {
				if _, esiste := comportamenti[chiave]; !esiste {
					comportamenti[chiave] = id
				}
			}
		}
	}
	usati := map[string]bool{}
	for _, f := range voci(mostro["fasi"]) {
		nome, _ := f["nome"].(string)
		slug := common.SlugNome(nome)
		if slug == "" {
			slug = idSenzaNome
		}
		id := prefissoFase + slug
		for n := 2; usati[id]; n++ {
			id = fmt.Sprintf("%s%s-%d", prefissoFase, slug, n)
		}
		usati[id] = true
		f["id"] = id
		assegnaIdentificativi(f, base)
		if innesco, ok := f["innesco"].(map[string]interface{}); ok {
			if rif, ok := innesco["id-comportamento"].(string); ok {
				if nuovo, trovato := comportamenti[rif]; trovato {
					innesco["id-comportamento"] = nuovo
				} else if nuovo, trovato := comportamenti[chiaveNome(rif)]; trovato {
					innesco["id-comportamento"] = nuovo
				}
			}
		}
	}
}
