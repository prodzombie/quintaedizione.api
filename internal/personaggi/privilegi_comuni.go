package personaggi

import (
	"fmt"
	"strings"
)

// La stessa logica per i privilegi di qualsiasi fonte (richiesta dell'utente
// del 6/12/2026): classe e sottoclasse hanno tabella (valori e risorse per
// livello), privilegi e opzioni da scegliere, letti allo stesso modo; un
// tratto di classe, sottoclasse, specie, lignaggio o talento e un'opzione
// scelta (di una Scelta o di un gruppo di opzioni) danno le stesse parti
// strutturate (effetti, attacchi, cure, azioni, incantesimi, risorse, prove,
// ingredienti), applicate da benefici.

// parteDiClasse: la classe o la sua sottoclasse, con i blocchi per livello in
// ordine e i gruppi di opzioni.
type parteDiClasse struct {
	f       fonte
	livelli []doc
	opzioni []doc
}

// tabellaDiClasse mette in scheda i valori (chiave "valori-di-classe") o le
// risorse ("risorse-di-classe") della tabella fino al livello raggiunto: per
// ogni nome vale la riga del livello più alto (valore e risorsa sostituiscono
// la riga omonima della stessa origine). Le classi hanno una riga per ogni
// livello; le sottoclassi le scrivono solo dove cambiano.
func (c *calcolo) tabellaDiClasse(p parteDiClasse, livello int, chiave string) {
	f := p.f
	f.livello = livello
	for _, l := range p.livelli {
		if intero(l, "livello-classe") > livello {
			continue
		}
		for _, x := range elenco(l, chiave) {
			if chiave == "valori-di-classe" {
				c.valore(x, f)
			} else {
				c.risorsa(x, f)
			}
		}
	}
}

// benefici applica le parti strutturate di x: il tratto t stesso (x nil)
// oppure un'opzione scelta di una sua Scelta; indice è la posizione del
// privilegio di t in scheda.Privilegi, a cui vanno le cure, le azioni e i
// requisiti. Attacchi, cure, azioni e requisiti si calcolano alla fine
// (attacchiEAzioniDeiTratti), quando punteggi e bonus sono definitivi.
func (c *calcolo) benefici(f fonte, t, x doc, indice int, condizione string) {
	parte := t
	if x == nil {
		x = t
	} else {
		// l'opzione con il nome suo, il tipo di azione del tratto, e le risorse
		// del tratto e sue (a cui i costi si collegano per id o per nome)
		parte = doc{"nome": primoNonVuoto(testo(x, "nome"), testo(t, "nome")), "tipo-azione": testo(t, "tipo-azione"),
			"risorse": append(append([]interface{}{}, lista(t, "risorse")...), lista(x, "risorse")...)}
		for _, k := range []string{"attacchi", "cure", "azioni", "prove", "ingredienti"} {
			if v, ok := x[k]; ok {
				parte[k] = v
			}
		}
	}
	quante := 0
	for _, k := range []string{"attacchi", "cure", "azioni", "prove", "ingredienti"} {
		quante += len(elenco(x, k))
	}
	if quante > 0 {
		c.trattiAzioni = append(c.trattiAzioni, trattoConAzioni{f: f, t: parte, indice: indice})
	}
	c.applicaEffetti(f, elenco(x, "effetti"), condizione, nil)
	for _, r := range elenco(x, "risorse") {
		c.risorsa(r, f)
	}
	c.incantesimiDelTratto(f, t, elenco(x, "incantesimi"))
}

// caratteristicaDellaClasse: la caratteristica con cui la classe lancia
// incantesimi. Se la classe ne propone più d'una
// (Classe.caratteristiche-da-incantatore), il personaggio sceglie: la scelta
// va in Scheda.Scelte con l'id «<id classe>-caratteristica-da-incantatore»;
// senza risposta vale caratteristica-da-incantatore, o la prima proposta.
func (c *calcolo) caratteristicaDellaClasse(cl *classeInUso) string {
	car := testo(cl.doc, "caratteristica-da-incantatore")
	ammesse := stringhe(cl.doc, "caratteristiche-da-incantatore")
	if len(ammesse) < 2 {
		return car
	}
	f := fonte{tipo: "Classe", id: cl.scelta.IDClasse, nome: cl.nome, livello: cl.scelta.Livello, classe: cl.nome, idClasse: cl.scelta.IDClasse}
	id := cl.scelta.IDClasse + "-caratteristica-da-incantatore"
	riga := SceltaScheda{IDScelta: id, Categoria: CategoriaCaratteristicaIncantatore, Descrizione: "con quale caratteristica lanci gli incantesimi della classe",
		Tratto: "Incantesimi", NumeroScelte: 1, Opzioni: ammesse, Valori: []string{}, Origine: f.origine()}
	valori := c.risposte[id]
	c.risposteUsate[id] = true
	switch {
	case len(valori) > 0 && contiene(ammesse, strings.TrimSpace(valori[0])):
		car = strings.TrimSpace(valori[0])
		riga.Valori = []string{car}
	case len(valori) > 0:
		c.avviso("scelte: %q non è tra le caratteristiche da incantatore di %s (%s)", valori[0], cl.nome, strings.Join(ammesse, ", "))
	}
	if car == "" || !contiene(ammesse, car) {
		car = ammesse[0]
	}
	c.scheda.Scelte = append(c.scheda.Scelte, riga)
	return car
}

// lista: il valore di una chiave come elenco generico (vuoto se non lo è)
func lista(d doc, chiave string) []interface{} {
	v, _ := d[chiave].([]interface{})
	return v
}

// requisitiDelTratto: prove e ingredienti di un tratto o di un'opzione, in parole.
func (c *calcolo) requisitiDelTratto(x doc, f fonte) []string {
	var out []string
	for _, i := range elenco(x, "ingredienti") {
		if t := testoIngrediente(i); t != "" {
			out = append(out, "Ingredienti: "+t)
		}
	}
	for _, p := range elenco(x, "prove") {
		if t := c.testoProva(p, f); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// testoProva: «Preparazione: prova di Atletica CD 12; se riesce, …; se
// fallisce, l'ingrediente diventa inutilizzabile.»
func (c *calcolo) testoProva(p doc, f fonte) string {
	cosa := ""
	switch ab, car := testo(p, "abilità"), testo(p, "caratteristica"); {
	case ab != "" && car != "":
		cosa = fmt.Sprintf("prova di %s (%s)", car, ab)
	case ab != "":
		cosa = "prova di " + ab
	case car != "":
		cosa = "prova di " + car
	default:
		cosa = "prova"
	}
	cd := ""
	if v, ok := numero(p, "cd"); ok && v > 0 {
		cd = fmt.Sprint(int(v))
	} else if fm := oggetto(p, "formula-cd"); fm != nil {
		if v, ok := c.massimoDaFormula(fm, f); ok {
			cd = fmt.Sprint(v)
		}
	}
	if cd == "" {
		cd = strings.TrimSpace(testo(p, "descrizione-cd"))
	}
	t := cosa
	if cd != "" {
		t += " CD " + cd
	}
	if nome := strings.TrimSpace(testo(p, "nome")); nome != "" {
		t = nome + ": " + t
	} else {
		t = strings.ToUpper(t[:1]) + t[1:]
	}
	if s := strings.TrimSuffix(strings.TrimSpace(testo(p, "al-successo")), "."); s != "" {
		t += "; se riesce, " + minuscolaIniziale(s)
	}
	if s := strings.TrimSuffix(strings.TrimSpace(testo(p, "al-fallimento")), "."); s != "" {
		t += "; se fallisce, " + minuscolaIniziale(s)
	}
	return t + "."
}

// testoIngrediente: «2 × Parti di non morto (di un Non morto; si conservano 3 giorni)»
func testoIngrediente(i doc) string {
	nome := primoNonVuoto(testo(i, "nome"), testo(i, "tipo-creatura"), nomeDaID(testo(i, "id-mostro")), nomeDaID(testo(i, "id-oggetto")), testo(i, "descrizione"))
	if nome == "" {
		return ""
	}
	if q := intero(i, "quantita"); q > 1 {
		nome = fmt.Sprintf("%d × %s", q, nome)
	}
	var note []string
	if tc := testo(i, "tipo-creatura"); tc != "" && !strings.EqualFold(tc, testo(i, "nome")) && testo(i, "nome") != "" {
		note = append(note, "di un "+tc)
	}
	if g := intero(i, "giorni-di-conservazione"); g > 0 {
		if g == 1 {
			note = append(note, "si conserva 1 giorno")
		} else {
			note = append(note, fmt.Sprintf("si conservano %d giorni", g))
		}
	}
	if d := strings.TrimSpace(testo(i, "descrizione")); d != "" && d != nome {
		note = append(note, strings.TrimSuffix(d, "."))
	}
	if len(note) > 0 {
		nome += " (" + strings.Join(note, "; ") + ")"
	}
	return nome
}

// nomeDaID: un id del catalogo come nome leggibile («ghoul-dnd-2024» → «ghoul»);
// gli id dei contenuti degli utenti restano come sono
func nomeDaID(id string) string {
	if id == "" || strings.HasPrefix(id, "cu-") {
		return id
	}
	return strings.ReplaceAll(strings.TrimSuffix(id, "-dnd-2024"), "-", " ")
}

func minuscolaIniziale(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	if len(r) > 1 && strings.ToUpper(string(r[1])) == string(r[1]) && strings.ToLower(string(r[1])) != string(r[1]) {
		return s // una sigla (CA, PF) resta com'è
	}
	return strings.ToLower(string(r[0])) + string(r[1:])
}

// testoSostituzione: GruppoOpzioniClasse.sostituzione in parole
// («1 dopo un riposo lungo», «tutte a ogni nuovo livello»)
func testoSostituzione(s doc) string {
	if s == nil {
		return ""
	}
	quando := map[string]string{"Riposo breve": "dopo un riposo breve", "Riposo lungo": "dopo un riposo lungo", "Nuovo livello": "a ogni nuovo livello"}[testo(s, "quando")]
	if quando == "" {
		return ""
	}
	quante := "tutte"
	if n := intero(s, "quante"); n > 0 {
		quante = fmt.Sprint(n)
	}
	return quante + " " + quando
}
