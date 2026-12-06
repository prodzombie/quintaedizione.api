package personaggi

import (
	"fmt"
	"strconv"
	"strings"
)

// Bersaglio, innesco, effetti collegati, iniziativa, critico e modifiche agli
// incantesimi (richiesta dell'utente del 5/12/2026, sette proposte):
//   - un effetto con un bersaglio diverso da chi lo possiede (alleati, nemici,
//     creature…) non entra nei valori della scheda, a meno che includa anche
//     sé stesso: si legge tra gli altri effetti, con il bersaglio in parole;
//   - un effetto con un innesco vale come uno con una condizione: si legge,
//     con l'innesco in parole;
//   - «attiva» collega gli effetti per nome: un nome che il personaggio non ha
//     diventa un avviso;
//   - la soglia di critico sui tiri propri va negli attacchi (Critico);
//   - i TipoModIncantesimo sempre attivi cambiano tempo di lancio, gittata,
//     componenti e concentrazione degli incantesimi della scheda.

type modificaIncantesimo struct {
	m     doc
	fonte string
}

type attivazione struct {
	nome, effetto, fonte string
}

// testoBersaglio: il bersaglio in parole («fino a 3 alleati visibili entro 9 m»)
func (c *calcolo) testoBersaglio(b doc, f fonte) string {
	if b == nil {
		return ""
	}
	tipo := testo(b, "tipo")
	desc := strings.TrimSpace(testo(b, "descrizione"))
	nomi := map[string][2]string{
		"Creatura": {"una creatura", "creature"}, "Alleato": {"un alleato", "alleati"}, "Nemico": {"un nemico", "nemici"},
		"Oggetto": {"un oggetto", "oggetti"},
	}
	parti := []string{}
	switch tipo {
	case "", "Sé stesso":
		if desc != "" {
			return desc
		}
		return "sé stesso"
	case "Punto":
		parti = append(parti, "un punto")
	case "Area":
		area := "un'area"
		if forma := testo(b, "forma-area"); forma != "" {
			area = forma
			if d := misuraTesto(oggetto(b, "dimensione-area")); d != "" {
				area += " di " + d
			}
		}
		parti = append(parti, area)
	default:
		n := intero(b, "numero")
		quanti := ""
		if fm := oggetto(b, "numero-formula"); fm != nil {
			if v, ok := c.massimoDaFormula(fm, f); ok {
				n = v
			} else if d := testo(fm, "descrizione"); d != "" {
				quanti = d
			}
		}
		nome := nomi[tipo]
		switch {
		case quanti != "":
			parti = append(parti, quanti+" "+nome[1])
		case n > 1:
			parti = append(parti, fmt.Sprintf("fino a %d %s", n, nome[1]))
		default:
			parti = append(parti, nome[0])
		}
		if vero(b, "visibile") {
			if n > 1 || quanti != "" {
				parti = append(parti, "visibili")
			} else {
				parti = append(parti, "visibile")
			}
		}
	}
	if g := misuraTesto(oggetto(b, "gittata")); g != "" {
		parti = append(parti, "entro "+g)
	}
	t := strings.Join(parti, " ")
	if vero(b, "sé-incluso") {
		t = "sé stesso e " + t
	}
	if desc != "" {
		t += " (" + desc + ")"
	}
	return t
}

// suAltri: l'effetto ha un bersaglio diverso da chi lo possiede, che non
// include sé stesso; restituisce il bersaglio in parole
func (c *calcolo) suAltri(e doc, f fonte) (string, bool) {
	b := oggetto(e, "bersaglio")
	if b == nil {
		return "", false
	}
	if tipo := testo(b, "tipo"); tipo == "" || tipo == "Sé stesso" || vero(b, "sé-incluso") {
		return "", false
	}
	return c.testoBersaglio(b, f), true
}

var chiInnesco = map[string]string{"Bersaglio": "del bersaglio", "Alleato": "di un alleato", "Nemico": "di un nemico", "Qualsiasi creatura": "di una creatura"}

// testoInnesco: l'innesco in parole («quando i punti ferita del bersaglio
// scendono al 50% o meno», «all'inizio del turno», «quando si attiva «Ira»»)
func testoInnesco(i doc) string {
	if i == nil {
		return ""
	}
	evento := testo(i, "evento")
	chi := chiInnesco[testo(i, "soggetto")]
	desc := strings.TrimSpace(testo(i, "descrizione"))
	var t string
	switch evento {
	case "Soglia di punti ferita":
		// «scendono al 50% o meno», «scendono a 10 o meno», «salgono sopra il 50%»
		di := chi
		if di == "" {
			di = "propri"
		}
		sotto, sopra := "", ""
		if p, ok := numero(i, "soglia-percentuale"); ok {
			sotto, sopra = fmt.Sprintf("al %d%%", int(p)), fmt.Sprintf("il %d%%", int(p))
		} else if v, ok := numero(i, "soglia-punti-ferita"); ok {
			sotto, sopra = fmt.Sprintf("a %d", int(v)), fmt.Sprint(int(v))
		}
		if testo(i, "verso") == "Sopra" {
			t = strings.TrimSpace(fmt.Sprintf("quando i punti ferita %s salgono sopra %s", di, sopra))
		} else {
			t = strings.TrimSpace(fmt.Sprintf("quando i punti ferita %s scendono %s o meno", di, sotto))
		}
	case "Effetto attivato":
		t = "quando si attiva «" + testo(i, "effetto-sorgente") + "»"
	case "Inizio del turno", "Fine del turno":
		t = map[string]string{"Inizio del turno": "all'inizio del turno", "Fine del turno": "alla fine del turno"}[evento]
		if chi != "" {
			t += " " + chi
		}
	case "Altro", "":
		t = desc
		desc = ""
	default:
		t = strings.ToLower(evento[:1]) + evento[1:]
		if chi != "" {
			t += " (riferito " + strings.Replace(strings.Replace(chi, "di un", "a un", 1), "del ", "al ", 1) + ")"
		}
	}
	if vero(i, "una-volta-per-turno") {
		t += ", una volta per turno"
	}
	if desc != "" {
		t += " (" + desc + ")"
	}
	return strings.TrimSpace(t)
}

// registraAttivazioni ricorda i nomi degli effetti e ciò che attivano, per
// l'avviso sugli effetti che il personaggio non ha
func (c *calcolo) registraAttivazioni(e doc, f fonte) {
	if c.nomiEffetti == nil {
		c.nomiEffetti = map[string]bool{}
	}
	for _, k := range []string{"nome", "id"} {
		if n := strings.ToLower(strings.TrimSpace(testo(e, k))); n != "" {
			c.nomiEffetti[n] = true
		}
	}
	for _, a := range stringhe(e, "attiva") {
		if a = strings.TrimSpace(a); a != "" {
			c.attivazioni = append(c.attivazioni, attivazione{nome: a, effetto: primoNonVuoto(testo(e, "nome"), testo(e, "descrizione")), fonte: f.nome})
		}
	}
}

// controllaAttivazioni: un effetto che ne attiva uno che il personaggio non
// ha (né come effetto né come privilegio) diventa un avviso
func (c *calcolo) controllaAttivazioni() {
	for _, p := range c.scheda.Privilegi {
		if c.nomiEffetti == nil {
			c.nomiEffetti = map[string]bool{}
		}
		c.nomiEffetti[strings.ToLower(strings.TrimSpace(p.Nome))] = true
	}
	for _, a := range c.attivazioni {
		if !c.nomiEffetti[strings.ToLower(a.nome)] {
			c.avviso("%s: l'effetto «%s» attiva «%s», che il personaggio non ha tra effetti e privilegi", a.fonte, a.effetto, a.nome)
		}
	}
}

// applicaCritico mette negli attacchi con un tiro per colpire la soglia di
// critico dei TipoModCritico sui tiri propri
func (c *calcolo) applicaCritico() {
	if len(c.critico) == 0 {
		return
	}
	for i := range c.scheda.Attacchi {
		a := &c.scheda.Attacchi[i]
		if a.Bonus == nil {
			continue
		}
		ambiti := []string{"Tutti"}
		switch a.Tipo {
		case "Arma":
			ambiti = append(ambiti, "Arma")
		case "Colpo senz'armi":
			ambiti = append(ambiti, "Colpo senz'armi")
		case "Incantesimo", "Oggetto magico":
			ambiti = append(ambiti, "Incantesimo")
		}
		minimo := 20
		for _, k := range ambiti {
			if v, ok := c.critico[k]; ok && v < minimo {
				minimo = v
			}
		}
		if minimo < 20 {
			a.Critico = minimo
		}
	}
}

// applicaModificheIncantesimi applica i TipoModIncantesimo sempre attivi agli
// incantesimi della scheda
func (c *calcolo) applicaModificheIncantesimi(inc *IncantesimiScheda) {
	if inc == nil || len(c.modIncantesimi) == 0 {
		return
	}
	for i := range inc.PerClasse {
		for j := range inc.PerClasse[i].Elenco {
			c.modificaIncantesimo(&inc.PerClasse[i].Elenco[j])
		}
	}
	for i := range inc.DaTratti {
		for j := range inc.DaTratti[i].Elenco {
			c.modificaIncantesimo(&inc.DaTratti[i].Elenco[j])
		}
	}
}

func (c *calcolo) modificaIncantesimo(v *IncantesimoScheda) {
	for _, mi := range c.modIncantesimi {
		m := mi.m
		if id := testo(m, "id-incantesimo"); id != "" && id != v.ID {
			continue
		}
		if scuole := stringhe(m, "scuole"); len(scuole) > 0 && !contiene(scuole, v.scuola) {
			continue
		}
		if livelli, ok := m["livelli"].([]interface{}); ok && len(livelli) > 0 {
			trovato := false
			for _, l := range livelli {
				if n, ok := l.(float64); ok && int(n) == v.Livello {
					trovato = true
				}
			}
			if !trovato {
				continue
			}
		}
		if cl := testo(m, "id-classe-lista"); cl != "" && !contiene(v.classi, cl) {
			continue
		}
		cambi := []string{}
		if t := strings.TrimSpace(testo(m, "tempo-di-lancio")); t != "" && t != v.TempoDiLancio {
			v.TempoDiLancio = t
			cambi = append(cambi, "tempo di lancio "+t)
		}
		if g := misuraTesto(oggetto(m, "gittata")); g != "" {
			v.Gittata = g
			cambi = append(cambi, "gittata "+g)
		} else if k, ok := numero(m, "gittata-moltiplicatore"); ok && k > 0 {
			if nuova, ok := moltiplicaGittata(v.Gittata, k); ok && nuova != v.Gittata {
				v.Gittata = nuova
				cambi = append(cambi, "gittata "+nuova)
			}
		}
		if tolte := stringhe(m, "componenti-tolte"); len(tolte) > 0 {
			if contiene(tolte, "M") {
				v.Materiale = false
			}
			cambi = append(cambi, "senza componenti "+strings.Join(tolte, ", "))
		}
		if b, ok := m["concentrazione"].(bool); ok && !b && v.Concentrazione {
			v.Concentrazione = false
			cambi = append(cambi, "senza concentrazione")
		}
		if len(cambi) > 0 {
			v.Modifiche = append(v.Modifiche, strings.Join(cambi, "; ")+" ("+mi.fonte+")")
		}
	}
}

// moltiplicaGittata: «18 m» × 2 → «36 m»; false se la gittata non comincia con un numero
func moltiplicaGittata(g string, k float64) (string, bool) {
	g = strings.TrimSpace(g)
	i := 0
	for i < len(g) && (g[i] >= '0' && g[i] <= '9' || g[i] == '.' || g[i] == ',') {
		i++
	}
	if i == 0 {
		return g, false
	}
	n, err := strconv.ParseFloat(strings.Replace(g[:i], ",", ".", 1), 64)
	if err != nil {
		return g, false
	}
	return strings.Replace(strconv.FormatFloat(n*k, 'f', -1, 64), ".", ",", 1) + g[i:], true
}
