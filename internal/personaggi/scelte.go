package personaggi

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Le scelte dei tratti (schema Scelta) e le risposte del personaggio.
//
// Ogni tratto che il personaggio ha può chiedere una scelta: un talento,
// un'abilità, una caratteristica, una lingua. La scelta ha un id stabile; il
// personaggio risponde in Personaggio.Scelte con quell'id e i valori. Qui la
// risposta viene applicata (le opzioni con i loro modificatori, i talenti da
// aggiungere) e la scelta finisce in Scheda.Scelte con ciò che è stato
// risposto, così chi mostra la scheda sa cosa resta da scegliere.

const (
	categoriaTalentoOrigine = "Origine"
	categoriaTalentoStile   = "Stile di combattimento"
	categoriaTalentoEpico   = "Dono Epico"
	categoriaTalentoLibera  = "Qualsiasi"
	// CategoriaOpzioneDiClasse è la categoria, in Scheda.Scelte, della scelta
	// delle opzioni di un gruppo della classe (Metamagia, Suppliche occulte)
	CategoriaOpzioneDiClasse = "Opzione di classe"
)

// talentoScelto è un talento indicato come risposta a una scelta: porta con
// sé il posto che occupa, per controllarne la categoria.
type talentoScelto struct {
	id        string
	categoria string // quella che il posto chiede; vuota se va bene ogni talento
	posto     string // "Guerriero 1º, Stile di combattimento"
}

var (
	reMassimoCaratteristica = regexp.MustCompile(`massimo di (\d+)`)
	rePrerequisitoLivello   = regexp.MustCompile(`^(\d+)º livello o superiore$`)
	rePrerequisitoPunteggio = regexp.MustCompile(`^(.+?) (\d+) o superiore$`)
)

// categoriaTalento dice quale categoria di talento una scelta chiede. Il
// catalogo la dà in `categoria-talento`; per i contenuti che non l'hanno si
// ricava dal nome del privilegio e dal testo della scelta.
func categoriaTalento(scelta doc, privilegio string) string {
	if c := testo(scelta, "categoria-talento"); c != "" {
		return c
	}
	t := strings.ToLower(privilegio + " " + testo(scelta, "descrizione"))
	switch {
	case strings.Contains(t, "stile di combattimento"):
		return categoriaTalentoStile
	case strings.Contains(t, "dono epico"):
		return categoriaTalentoEpico
	case strings.Contains(t, "origini"):
		return categoriaTalentoOrigine
	}
	return ""
}

// scelta registra una scelta di un tratto e applica la risposta del
// personaggio, se c'è; indice è la posizione del privilegio del tratto in
// scheda.Privilegi (a cui vanno cure, azioni e requisiti delle opzioni).
func (c *calcolo) scelta(f fonte, tratto, s doc, indice int) {
	id, categoria := testo(s, "id"), testo(s, "categoria")
	quante := intero(s, "numero-scelte")
	if quante < 1 {
		quante = 1
	}
	riga := SceltaScheda{IDScelta: id, Categoria: categoria, Descrizione: testo(s, "descrizione"), Tratto: testo(tratto, "nome"),
		NumeroScelte: quante, Opzioni: []string{}, Valori: []string{}, Origine: f.origine(), SostituisceIncantesimi: vero(s, "sostituisce-incantesimi")}
	if fi := oggetto(s, "filtro-incantesimi"); fi != nil {
		riga.FiltroIncantesimi = &FiltroIncantesimiScheda{Classi: stringhe(fi, "classi")}
		if _, ok := numero(fi, "livello"); ok {
			l := intero(fi, "livello")
			riga.FiltroIncantesimi.Livello = &l
		}
	}
	opzioni := elenco(s, "opzioni")
	for _, o := range opzioni {
		riga.Opzioni = append(riga.Opzioni, testo(o, "nome"))
	}
	posto := f.nome
	if f.livello > 0 {
		posto += " " + strconv.Itoa(f.livello) + "º"
	}
	posto += ", " + riga.Tratto

	var valori []string
	if id != "" {
		valori = c.risposte[id]
		c.risposteUsate[id] = true
	}
	if len(valori) > quante {
		c.avviso("scelte: %s chiede %d risposte, ne sono indicate %d: valgono le prime", posto, quante, len(valori))
		valori = valori[:quante]
	}

	if categoria == "Talento" {
		chiesta := categoriaTalento(s, riga.Tratto)
		riga.CategoriaTalento = chiesta
		spettante := chiesta
		if spettante == "" {
			spettante = categoriaTalentoLibera
		}
		for i := 0; i < quante; i++ {
			c.scheda.TalentiSpettanti = append(c.scheda.TalentiSpettanti, TalentoSpettante{Categoria: spettante, IDScelta: id, Origine: f.origine()})
		}
		for _, v := range valori {
			c.talentiDaScelte = append(c.talentiDaScelte, talentoScelto{id: v, categoria: chiesta, posto: posto})
		}
		riga.Valori = append(riga.Valori, valori...)
		c.scheda.Scelte = append(c.scheda.Scelte, riga)
		return
	}

	for _, v := range valori {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if len(opzioni) > 0 {
			var scelta doc
			for _, o := range opzioni {
				if strings.EqualFold(testo(o, "nome"), v) {
					scelta = o
				}
			}
			if scelta == nil {
				c.avviso("scelte: %q non è tra le opzioni di %s (%s)", v, posto, strings.Join(riga.Opzioni, ", "))
				continue
			}
			if contiene(riga.Valori, testo(scelta, "nome")) {
				c.avviso("scelte: %q è indicata due volte in %s", v, posto)
				continue
			}
			// i benefici dell'opzione, come quelli di un tratto: i modificatori
			// e poi effetti, attacchi, cure, azioni, incantesimi (es. la terra
			// del Circolo della Terra), risorse, prove e ingredienti
			c.applicaEffetti(f, []doc{{"modificatori": scelta["modificatori"]}}, "", nil)
			c.benefici(f, tratto, scelta, indice, "")
			if categoria == CategoriaCaratteristicaIncantatore {
				c.carIncantatore[famigliaFonte(f)] = testo(scelta, "nome")
			}
			riga.Valori = append(riga.Valori, testo(scelta, "nome"))
			continue
		}
		// senza opzioni la scelta è libera nella categoria
		switch categoria {
		case "Abilità":
			nota := ""
			for _, a := range AbilitaScheda {
				if strings.EqualFold(a.Nome, v) {
					nota = a.Nome
				}
			}
			switch {
			case nota != "" && strings.HasPrefix(strings.ToLower(riga.Descrizione), "maestria"):
				c.competente(nota, 2)
				v = nota
			case nota != "":
				c.competente(nota, 1)
				v = nota
			case strings.Contains(strings.ToLower(riga.Descrizione), "strument"):
				// "tre abilità o strumenti a scelta": ciò che non è un'abilità è uno strumento
				c.strumenti = aggiungiUnico(c.strumenti, v)
			default:
				c.avviso("scelte: %q non è un'abilità (%s)", v, posto)
				continue
			}
		case "Caratteristica":
			if !contiene(Caratteristiche, v) {
				c.avviso("scelte: %q non è una caratteristica (%s)", v, posto)
				continue
			}
			massimo := 20
			if m := reMassimoCaratteristica.FindStringSubmatch(riga.Descrizione); m != nil {
				massimo, _ = strconv.Atoi(m[1])
			}
			c.fonteCorrente = f
			c.applica(doc{"tipo-modificatore": "TipoModBonusCaratteristica", "caratteristica": v, "valore": 1.0, "massimo": float64(massimo)}, nil)
		case "Lingua":
			c.scheda.Lingue = voce(c.scheda.Lingue, v, f)
		case "Incantesimo":
			// l'id di un incantesimo del catalogo: filtro e lista si
			// controllano quando si leggono gli incantesimi (incantesimiDeiTratti)
			c.incantesimoScelto(f, tratto, s, v)
		case CategoriaCaratteristicaIncantatore:
			if !contiene(Caratteristiche, v) {
				c.avviso("scelte: %q non è una caratteristica (%s)", v, posto)
				continue
			}
			c.carIncantatore[famigliaFonte(f)] = v
		}
		riga.Valori = append(riga.Valori, v)
	}
	c.scheda.Scelte = append(c.scheda.Scelte, riga)
}

// opzioniDiClasse registra, per ogni gruppo di opzioni della classe o della
// sottoclasse (opzioni-di-classe: Metamagia, Suppliche occulte;
// opzioni-di-sottoclasse), la scelta delle opzioni che spettano al livello
// raggiunto (per livello, o con la formula del gruppo), e applica le
// risposte: le opzioni scelte diventano privilegi della scheda, con le parti
// strutturate di un tratto. Una risposta che non è un'opzione del gruppo, o
// ripetuta senza che l'opzione sia ripetibile, non vale; un prerequisito non
// soddisfatto (livello della classe, un'altra opzione richiesta) è un
// avviso, come per i talenti. Le altre parti del prerequisito ("un
// trucchetto da warlock che infligge danni") non si controllano.
func (c *calcolo) opzioniDiClasse(f fonte, gruppi []doc, livello int) {
	for _, g := range gruppi {
		id := testo(g, "id")
		quante, dal := 0, 0
		for _, n := range elenco(g, "numero-per-livello") {
			if l := intero(n, "livello"); l <= livello && l >= dal {
				quante, dal = intero(n, "numero"), l
			}
		}
		if fm := oggetto(g, "formula-numero"); fm != nil {
			if v, ok := c.massimoDaFormula(fm, f); ok {
				quante = v
			}
		}
		tratto := testo(g, "privilegio")
		if tratto == "" {
			tratto = testo(g, "nome")
		}
		posto := fmt.Sprintf("%s %dº, %s", f.nome, livello, tratto)
		if id == "" || quante < 1 {
			continue
		}
		riga := SceltaScheda{IDScelta: id, Categoria: CategoriaOpzioneDiClasse, Descrizione: testo(g, "nome"), Tratto: tratto,
			NumeroScelte: quante, Opzioni: []string{}, Valori: []string{}, Origine: f.origine(),
			Sostituzione: testoSostituzione(oggetto(g, "sostituzione"))}
		opzioni := elenco(g, "opzioni")
		perID := map[string]doc{}
		for _, o := range opzioni {
			riga.Opzioni = append(riga.Opzioni, testo(o, "nome"))
			perID[testo(o, "id")] = o
		}
		valori := c.risposte[id]
		c.risposteUsate[id] = true
		if len(valori) > quante {
			c.avviso("scelte: %s chiede %d opzioni, ne sono indicate %d: valgono le prime", posto, quante, len(valori))
			valori = valori[:quante]
		}
		var scelte []doc
		for _, v := range valori {
			v = strings.TrimSpace(v)
			if v == "" {
				continue
			}
			var o doc
			for _, x := range opzioni {
				if strings.EqualFold(testo(x, "nome"), v) || testo(x, "id") == v {
					o = x
				}
			}
			if o == nil {
				c.avviso("scelte: %q non è tra le opzioni di %s", v, posto)
				continue
			}
			if contiene(riga.Valori, testo(o, "nome")) && !vero(o, "ripetibile") {
				c.avviso("scelte: %s è indicata due volte in %s e non è ripetibile", testo(o, "nome"), posto)
				continue
			}
			riga.Valori = append(riga.Valori, testo(o, "nome"))
			scelte = append(scelte, o)
		}
		var privilegi []doc
		for _, o := range scelte {
			nome := testo(o, "nome")
			if minimo := intero(o, "livello-minimo"); minimo > livello {
				c.avviso("scelte: %s richiede il %dº livello da %s (%s è al %dº)", nome, minimo, f.nome, f.nome, livello)
			}
			for _, richiesta := range stringhe(o, "id-opzioni-richieste") {
				presente := false
				for _, s := range scelte {
					presente = presente || testo(s, "id") == richiesta
				}
				if !presente {
					citata := testo(perID[richiesta], "nome")
					if citata == "" {
						citata = richiesta
					}
					c.avviso("scelte: %s richiede anche %s, che non è tra le opzioni scelte in %s", nome, citata, posto)
				}
			}
			// l'opzione scelta è un tratto: nome, testo e parti strutturate
			// (effetti, attacchi, cure, azioni, incantesimi, risorse, prove,
			// ingredienti); il prerequisito è già stato controllato
			p := doc{}
			for k, v := range o {
				switch k {
				case "id", "prerequisito", "livello-minimo", "id-opzioni-richieste", "ripetibile":
				default:
					p[k] = v
				}
			}
			privilegi = append(privilegi, p)
		}
		c.scheda.Scelte = append(c.scheda.Scelte, riga)
		c.tratti(f, privilegi)
	}
}

// controllaTalento confronta un talento con il posto che occupa e con i suoi
// prerequisiti; ciò che non torna è un avviso, la scheda si calcola comunque.
func (c *calcolo) controllaTalento(talento doc, scelto talentoScelto, totale int) {
	nome := testo(talento, "nome")
	switch scelto.categoria {
	case categoriaTalentoOrigine:
		if testo(talento, "categoria") != categoriaTalentoOrigine {
			c.avviso("talenti: %s non è un talento Origine, che è ciò che dà %s", nome, scelto.posto)
		}
	case categoriaTalentoStile:
		if testo(talento, "sotto-categoria") != categoriaTalentoStile {
			c.avviso("talenti: %s non è un talento Stile di combattimento, che è ciò che dà %s", nome, scelto.posto)
		}
	}
	for _, pre := range stringhe(talento, "prerequisiti") {
		if manca := c.prerequisitoMancante(strings.TrimSpace(pre), totale); manca != "" {
			c.avviso("talenti: %s richiede %s", nome, manca)
		}
	}
}

// prerequisitoMancante dice, per le forme di prerequisito che il catalogo
// usa, se il personaggio non lo soddisfa. Una forma non riconosciuta non dà
// avvisi.
func (c *calcolo) prerequisitoMancante(pre string, totale int) string {
	if m := rePrerequisitoLivello.FindStringSubmatch(pre); m != nil {
		if livello, _ := strconv.Atoi(m[1]); totale < livello {
			return fmt.Sprintf("il %dº livello (il personaggio è al %dº)", livello, totale)
		}
		return ""
	}
	if privilegio, ok := strings.CutPrefix(pre, "privilegio "); ok {
		// il privilegio Incantesimi del warlock si chiama Magia del patto
		ammessi := []string{privilegio}
		if strings.EqualFold(privilegio, "Incantesimi") {
			ammessi = append(ammessi, "Magia del patto")
		}
		for _, p := range c.scheda.Privilegi {
			if p.Origine.Tipo != "Classe" && p.Origine.Tipo != "Sottoclasse" {
				continue
			}
			for _, a := range ammessi {
				if strings.EqualFold(strings.TrimSpace(p.Nome), a) {
					return ""
				}
			}
		}
		return "il privilegio " + privilegio
	}
	if m := rePrerequisitoPunteggio.FindStringSubmatch(pre); m != nil {
		minimo, _ := strconv.Atoi(m[2])
		caratteristiche := strings.Split(m[1], " o ")
		note := 0
		for _, car := range caratteristiche {
			car = strings.TrimSpace(car)
			if !contiene(Caratteristiche, car) {
				continue
			}
			note++
			if c.punteggi[car] >= minimo {
				return ""
			}
		}
		if note == len(caratteristiche) {
			return pre
		}
	}
	return ""
}

// validaRisposte controlla la forma delle risposte: un id per risposta, mai
// due volte lo stesso.
func validaRisposte(risposte []RispostaScelta) error {
	viste := map[string]bool{}
	for _, r := range risposte {
		if strings.TrimSpace(r.IDScelta) == "" {
			return errRichiesta("scelte: ogni risposta indica l'id della scelta")
		}
		if viste[r.IDScelta] {
			return errRichiesta("scelte: la scelta %q ha più di una risposta", r.IDScelta)
		}
		viste[r.IDScelta] = true
	}
	return nil
}
