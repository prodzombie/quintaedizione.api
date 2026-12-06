package personaggi

import (
	"fmt"
	"strconv"
	"strings"
)

// Attacchi, cure e azioni dei tratti (richiesta dell'utente del 2/12/2026).
// I privilegi di classi e sottoclassi (e i tratti di specie, lignaggi e
// talenti) possono avere attacchi, cure e azioni strutturati
// (Tratto.attacchi, Tratto.cure, Tratto.azioni). La scheda li calcola
// alla fine, quando punteggi e bonus di competenza sono definitivi:
//   - gli attacchi vanno nella sezione Attacchi (tipo «Privilegio»), con il
//     tiro per colpire o la CD del tiro salvezza, i danni con la scalatura
//     per livello, la gittata o l'area e la risorsa che consumano;
//   - cure e azioni restano nel loro privilegio (PrivilegioScheda.Azioni),
//     in parole, con il tipo di azione e il costo.

type trattoConAzioni struct {
	f      fonte
	t      doc
	indice int // posizione del privilegio in scheda.Privilegi
}

// attacchiEAzioniDeiTratti calcola attacchi, cure e azioni dei tratti.
// carClassi: la caratteristica da incantatore di ogni classe (per id).
func (c *calcolo) attacchiEAzioniDeiTratti(carClassi map[string]string) {
	for _, x := range c.trattiAzioni {
		for _, a := range elenco(x.t, "attacchi") {
			c.scheda.Attacchi = append(c.scheda.Attacchi, c.attaccoDelTratto(x.f, x.t, a, carClassi))
		}
		var azioni []AzionePrivilegio
		tipoTratto := testo(x.t, "tipo-azione")
		if tipoTratto == "Nessuna" {
			tipoTratto = ""
		}
		for _, cu := range elenco(x.t, "cure") {
			azioni = append(azioni, AzionePrivilegio{Nome: primoNonVuoto(testo(cu, "nome"), testo(x.t, "nome")),
				TipoAzione: primoNonVuoto(testo(cu, "tipo-di-azione"), tipoTratto),
				Testo:      conCosto(c.conBersaglio(c.testoCuraTratto(cu, x.f, carClassi), cu, x.f), c.costo(cu, x.t))})
		}
		for _, az := range elenco(x.t, "azioni") {
			t := strings.TrimSpace(testo(az, "descrizione"))
			if tiro := oggetto(az, "tiro"); tiro != nil && intero(tiro, "numero-dadi") > 0 && testo(tiro, "tipo-di-dado") != "" {
				dadi := fmt.Sprintf("%d%s", intero(tiro, "numero-dadi"), testo(tiro, "tipo-di-dado"))
				if b := intero(tiro, "bonus"); b != 0 {
					dadi += " " + conSegno(b)
				}
				if t != "" {
					t = strings.TrimSuffix(t, ".") + ". "
				}
				t += "Tiro: " + dadi + "."
			}
			azioni = append(azioni, AzionePrivilegio{Nome: primoNonVuoto(testo(az, "nome"), testo(x.t, "nome")),
				TipoAzione: primoNonVuoto(testo(az, "tipo-azione"), tipoTratto), Testo: conCosto(c.conBersaglio(t, az, x.f), c.costo(az, x.t))})
		}
		// si aggiungono: un privilegio riceve le sue e quelle delle opzioni scelte
		if x.indice >= 0 && x.indice < len(c.scheda.Privilegi) {
			p := &c.scheda.Privilegi[x.indice]
			p.Azioni = append(p.Azioni, azioni...)
			p.Requisiti = append(p.Requisiti, c.requisitiDelTratto(x.t, x.f)...)
		}
	}
}

func primoNonVuoto(valori ...string) string {
	for _, v := range valori {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

// conBersaglio aggiunge il bersaglio (se non è sé stesso) in fondo al testo:
// «Recuperi 2d8 PF (bersaglio: un alleato entro 18 m).»
func (c *calcolo) conBersaglio(t string, x doc, f fonte) string {
	b := oggetto(x, "bersaglio")
	if b == nil {
		return t
	}
	tb := c.testoBersaglio(b, f)
	if tb == "" || tb == "sé stesso" {
		return t
	}
	t = strings.TrimSpace(t)
	if t == "" {
		return "Bersaglio: " + tb + "."
	}
	return strings.TrimSuffix(t, ".") + " (bersaglio: " + tb + ")."
}

// conCosto aggiunge il costo in fondo al testo: «Recuperi 1d10 + 3 PF (1 Recuperare energie).»
func conCosto(testo, costo string) string {
	testo = strings.TrimSpace(testo)
	if costo == "" {
		return testo
	}
	if testo == "" {
		return "Costa " + costo + "."
	}
	return strings.TrimSuffix(testo, ".") + " (" + costo + ")."
}

// costo: la risorsa consumata (ConsumoRisorsa), per nome o per id tra le
// risorse del tratto: «1 Soffio», «2 Punti di disciplina»
func (c *calcolo) costo(x, t doc) string {
	cr := oggetto(x, "consumo-risorsa")
	if cr == nil {
		return ""
	}
	nome := testo(cr, "nome-risorsa")
	if nome == "" {
		id := testo(cr, "id-risorsa")
		for _, r := range elenco(t, "risorse") {
			if testo(r, "id") == id {
				nome = testo(r, "nome")
			}
		}
		if nome == "" {
			nome = id
		}
	}
	if nome == "" {
		return ""
	}
	q := intero(cr, "quantità")
	if q < 1 {
		q = 1
	}
	return fmt.Sprintf("%d %s", q, nome)
}

// caratteristicaIncantatore: la caratteristica da incantatore della fonte
// (scelta in un tratto, o della classe); "" se non si sa
func (c *calcolo) caratteristicaIncantatore(f fonte, carClassi map[string]string) string {
	if car := c.carIncantatore[famigliaFonte(f)]; car != "" {
		return car
	}
	if f.idClasse != "" {
		return carClassi[f.idClasse]
	}
	return ""
}

// livelloFormula: il livello per scalature e moltiplicatori: della classe
// della fonte se la formula lo dice, altrimenti del personaggio
func (c *calcolo) livelloFormula(fm doc, f fonte) int {
	if testo(fm, "livello-riferimento") == "classe" && f.idClasse != "" {
		for _, cl := range c.p.Classi {
			if cl.IDClasse == f.idClasse {
				return cl.Livello
			}
		}
	}
	return c.p.LivelloTotale()
}

// testoFormula scrive una Formula: i dadi (con la scalatura per livello) e
// la parte fissa calcolata («1d10 + 3», «2», «2d8 + 4»); ok è false se la
// formula ha una caratteristica da incantatore che la fonte non ha.
func (c *calcolo) testoFormula(fm doc, f fonte, carClassi map[string]string) (string, bool) {
	ok := true
	copia := doc{}
	for k, v := range fm {
		copia[k] = v
	}
	if testo(copia, "caratteristica") == "Incantatore" {
		if car := c.caratteristicaIncantatore(f, carClassi); car != "" {
			copia["caratteristica"] = car
		} else {
			delete(copia, "caratteristica")
			ok = false
		}
	}
	livello := c.livelloFormula(copia, f)
	n, dado := intero(copia, "numero-di-dadi"), testo(copia, "tipo-di-dado")
	// una colonna a dado della tabella della classe (es. "Dado di Arti Marziali": 1d8)
	if nome := testo(copia, "valore-di-classe"); nome != "" {
		if v := c.valoreScheda(nome); strings.Contains(v, "d") {
			if k, d, ok := strings.Cut(v, "d"); ok {
				if x, err := strconv.Atoi(k); err == nil {
					n, dado = x, "d"+d
				}
			}
			delete(copia, "valore-di-classe")
		}
	}
	for _, s := range elenco(copia, "scalatura") {
		if livello >= intero(s, "livello") {
			if v := intero(s, "numero-di-dadi"); v > 0 {
				n = v
			}
			if d := testo(s, "tipo-di-dado"); d != "" {
				dado = d
			}
		}
	}
	// la parte fissa: massimoDaFormula senza dadi (con i dadi il minimo
	// vale per il totale, non per la parte fissa)
	delete(copia, "numero-di-dadi")
	delete(copia, "tipo-di-dado")
	if n > 0 && dado != "" {
		delete(copia, "minimo")
	}
	fisso, calcolabile := c.massimoDaFormula(copia, f)
	switch {
	case n > 0 && dado != "" && calcolabile && fisso != 0:
		return fmt.Sprintf("%d%s %s", n, dado, conSegnoSpaziato(fisso)), ok
	case n > 0 && dado != "":
		return fmt.Sprintf("%d%s", n, dado), ok
	case calcolabile:
		return strconv.Itoa(fisso), ok
	}
	return "", ok
}

// conSegnoSpaziato: «+ 3», «− 1»
func conSegnoSpaziato(n int) string {
	if n < 0 {
		return fmt.Sprintf("- %d", -n)
	}
	return fmt.Sprintf("+ %d", n)
}

// testoCuraTratto: «Recuperi 1d10 + 3 PF.», «Ottieni 2 PF temporanei.»
func (c *calcolo) testoCuraTratto(cu doc, f fonte, carClassi map[string]string) string {
	quanto, ok := "", true
	if fm := oggetto(cu, "valore"); fm != nil {
		quanto, ok = c.testoFormula(fm, f, carClassi)
	}
	if quanto == "" {
		// i campi della cura come una formula
		fm := doc{}
		for _, k := range []string{"numero-di-dadi", "tipo-di-dado", "scalatura"} {
			if v, esiste := cu[k]; esiste {
				fm[k] = v
			}
		}
		if _, esiste := cu["bonus"]; esiste {
			fm["valore-fisso"] = cu["bonus"]
		}
		if car := testo(cu, "caratteristica-associata"); car != "" && car != "Nessuna" && car != "Automatica" {
			fm["caratteristica"] = car
		}
		quanto, ok = c.testoFormula(fm, f, carClassi)
	}
	descrizione := strings.TrimSpace(testo(cu, "descrizione"))
	if quanto == "" {
		return descrizione
	}
	frase := "Recuperi " + quanto + " PF"
	if vero(cu, "punti-ferita-temporanei") {
		frase = "Ottieni " + quanto + " PF temporanei"
	}
	if !ok {
		frase += " (più il modificatore da incantatore, che manca)"
	}
	return frase + "."
}

// caratteristicaAttacco: la caratteristica del tiro per colpire e dei danni
// «Automatica»: Destrezza per gli attacchi a distanza, Forza per gli altri
func caratteristicaAttacco(a doc) string {
	car := testo(a, "caratteristica-associata")
	switch car {
	case "Nessuna":
		return ""
	case "", "Automatica":
		switch testo(a, "tipo") {
		case "Distanza":
			return "Destrezza"
		case "Melee":
			return "Forza"
		}
		if car == "Automatica" {
			return "Forza"
		}
		return ""
	}
	return car
}

// testoDanniTratto: «1d10 Acido o Fuoco», «1d6 + 3 Contundente»; la scalatura
// per livello del personaggio, il modificatore della caratteristica associata
func (c *calcolo) testoDanniTratto(danni []doc, f fonte, carAttacco string, carClassi map[string]string) string {
	parti := []string{}
	for _, d := range danni {
		fm := doc{}
		for _, k := range []string{"numero-di-dadi", "tipo-di-dado", "scalatura"} {
			if v, esiste := d[k]; esiste {
				fm[k] = v
			}
		}
		if _, esiste := d["bonus"]; esiste {
			fm["valore-fisso"] = d["bonus"]
		}
		switch car := testo(d, "caratteristica-associata"); car {
		case "", "Nessuna":
		case "Automatica":
			if carAttacco != "" {
				fm["caratteristica"] = carAttacco
			}
		default:
			fm["caratteristica"] = car
		}
		quanto, _ := c.testoFormula(fm, f, carClassi)
		tipi := []string{}
		for _, t := range elenco(d, "tipo-di-danno") {
			if nome := primoNonVuoto(testo(t, "tipo-di-danno"), testo(t, "tipo-di-condizione")); nome != "" {
				tipi = append(tipi, nome)
			}
		}
		if p := strings.TrimSpace(quanto + " " + strings.Join(tipi, " o ")); p != "" {
			parti = append(parti, p)
		}
	}
	return strings.Join(parti, " + ")
}

func misuraTesto(m doc) string {
	v, ok := numero(m, "valore")
	if !ok {
		return ""
	}
	u := testo(m, "unità-di-misura")
	if u == "" {
		u = "m"
	}
	return strings.Replace(strconv.FormatFloat(v, 'f', -1, 64), ".", ",", 1) + " " + u
}

// attaccoDelTratto: un Attacco di un tratto come attacco della scheda
func (c *calcolo) attaccoDelTratto(f fonte, t, a doc, carClassi map[string]string) AttaccoScheda {
	nome := primoNonVuoto(testo(a, "nome"), testo(t, "nome"))
	att := AttaccoScheda{Nome: nome, Tipo: "Privilegio", Competente: true, Fonte: f.nome}
	if tn := testo(t, "nome"); tn != "" && tn != nome {
		att.Fonte += " · " + tn
	}
	note := []string{}

	// gittata, portata o area
	luogo := []string{}
	if g := gittataIncantesimo(oggetto(a, "gittata")); g != "" {
		luogo = append(luogo, g)
	} else if p := misuraTesto(oggetto(a, "portata")); p != "" {
		luogo = append(luogo, "portata "+p)
	}
	if forma := testo(a, "forma-area-effetto"); forma != "" {
		luogo = append(luogo, strings.TrimSpace(forma+" "+misuraTesto(oggetto(a, "dimensione-area-effetto"))))
	}
	if tb := c.testoBersaglio(oggetto(a, "bersaglio"), f); tb != "" && tb != "sé stesso" {
		luogo = append(luogo, tb)
	}
	att.Gittata = strings.Join(luogo, ", ")

	uso := []string{}
	if ta := testo(a, "tipo-di-azione"); ta != "" && ta != "Azione" {
		uso = append(uso, strings.ToLower(ta))
	}
	if costo := c.costo(a, t); costo != "" {
		uso = append(uso, costo)
	}
	att.Uso = strings.Join(uso, ", ")

	carAtt := caratteristicaAttacco(a)
	switch ea := a["effetto-attacco"].(type) {
	case map[string]interface{}:
		// tiro salvezza: la CD fissa o dalla formula, i danni del fallimento
		ts := &TiroSalvezzaScheda{Caratteristica: testo(ea, "tiro-salvezza")}
		if al := testo(ea, "danni-al-successo"); al == "Metà" || al == "Nessuno" {
			ts.AlSuccesso = al
		}
		if cd, ok := numero(ea, "classe-difficoltà"); ok {
			x := int(cd)
			ts.ClasseDifficolta = &x
		} else if fm := oggetto(ea, "cd-formula"); fm != nil {
			if testo(fm, "caratteristica") == "Incantatore" {
				if car := c.caratteristicaIncantatore(f, carClassi); car != "" {
					copia := doc{}
					for k, v := range fm {
						copia[k] = v
					}
					copia["caratteristica"] = car
					fm = copia
				} else {
					fm = nil
				}
			}
			if fm != nil {
				if x, ok := c.massimoDaFormula(fm, f); ok {
					ts.ClasseDifficolta = &x
				}
			}
		}
		if ts.ClasseDifficolta == nil {
			note = append(note, "CD da calcolare")
		}
		att.TiroSalvezza = ts
		var danni []doc
		for _, e := range elenco(oggetto(ea, "fallimento"), "effetto") {
			if _, ok := e["tipo-di-danno"]; ok {
				danni = append(danni, e)
			}
		}
		att.Danno = c.testoDanniTratto(danni, f, carAtt, carClassi)
	case []interface{}:
		danni := elenco(a, "effetto-attacco")
		if vero(a, "colpisce-automaticamente") {
			note = append(note, "colpisce automaticamente")
		} else {
			b := intero(a, "bonus")
			if carAtt != "" {
				b += c.mod(carAtt)
			}
			switch testo(a, "tipo-competenza") {
			case "Non Competenza":
				att.Competente = false
			case "Mezza Competenza":
				b += c.bonus / 2
			case "Expertise":
				b += 2 * c.bonus
			default:
				b += c.bonus
			}
			att.Bonus = &b
		}
		att.Danno = c.testoDanniTratto(danni, f, carAtt, carClassi)
	}
	if d := strings.TrimSpace(testo(a, "descrizione")); d != "" {
		note = append(note, d)
	}
	att.Note = strings.Join(note, "; ")
	return att
}
