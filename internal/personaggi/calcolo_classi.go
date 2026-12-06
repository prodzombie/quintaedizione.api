package personaggi

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Il calcolo della scheda, per una o più classi (regole del multiclasse
// dell'SRD, "Creazione del personaggio"):
//
//   - il bonus di competenza viene dal livello complessivo;
//   - la classe iniziale dà tutte le sue competenze, le altre solo quelle
//     indicate in Classe.multiclasse;
//   - il massimo del dado vita vale solo al 1º livello complessivo;
//   - tra più modi di calcolare la classe armatura ne vale uno solo, il
//     migliore, e Attacco extra non è cumulativo;
//   - gli incantesimi si preparano classe per classe, ognuno con la
//     caratteristica della sua classe; gli slot sono comuni e, se più classi
//     hanno il privilegio Incantesimi, vengono dalla tabella "Incantatore
//     multiclasse"; la Magia del patto resta a parte.

// classeInUso è una classe scelta con ciò che il catalogo ne dice.
type classeInUso struct {
	scelta      ClassePersonaggio
	doc         doc
	nome        string
	riga        doc // il blocco del livello raggiunto
	livelli     []doc
	sottoclasse doc
	facce       int
	// pfPrimo e pfLivello: i punti ferita della classe al 1º livello e per
	// ogni livello dopo, senza Costituzione (Classe.punti-ferita, altrimenti
	// il massimo e la media per eccesso del dado vita)
	pfPrimo, pfLivello int
	// carIncantatore: la caratteristica da incantatore, scelta dal personaggio
	// se la classe ne propone più d'una
	carIncantatore string
}

// soddisfaPrerequisito dice se i punteggi arrivano a 13 nella caratteristica
// primaria della classe (in tutte, o in una, secondo la classe).
func (c *calcolo) soddisfaPrerequisito(classe doc) bool {
	primarie := oggetto(classe, "caratteristiche-primarie")
	nomi := stringhe(primarie, "elenco")
	if len(nomi) == 0 {
		return true
	}
	una := testo(primarie, "combinazione") == "una"
	tutte := true
	for _, car := range nomi {
		if c.punteggi[car] >= 13 {
			if una {
				return true
			}
		} else {
			tutte = false
		}
	}
	return tutte && !una
}

// slotMulticlasse legge dalla regola "Incantatore multiclasse" gli slot di
// un livello da incantatore.
func (s *service) slotMulticlasse(ctx context.Context, livello int) ([]SlotScheda, error) {
	regola, err := s.catalogo.Leggi(ctx, GenereRegola, IDRegolaIncantatoreMulticlasse)
	if err != nil {
		return nil, err
	}
	tabelle, _ := regola["tabelle"].([]interface{})
	if regola == nil || len(tabelle) == 0 {
		return nil, fmt.Errorf("personaggi: la regola %q con la tabella degli slot non è nel catalogo", IDRegolaIncantatoreMulticlasse)
	}
	righe, _ := tabelle[0].([]interface{})
	for _, r := range righe {
		riga, _ := r.(map[string]interface{})
		if testo(riga, "Livello") != strconv.Itoa(livello) {
			continue
		}
		out := []SlotScheda{}
		for n := 1; n <= 9; n++ {
			if quanti, err := strconv.Atoi(testo(riga, strconv.Itoa(n))); err == nil && quanti > 0 {
				out = append(out, SlotScheda{Livello: n, Numero: quanti})
			}
		}
		return out, nil
	}
	return nil, fmt.Errorf("personaggi: la tabella degli slot non ha il livello %d", livello)
}

// slotDellaRiga restituisce gli slot di un livello di classe e il livello più
// alto degli incantesimi che vi si possono preparare.
func slotDellaRiga(magia doc) ([]SlotScheda, int) {
	out, massimo := []SlotScheda{}, intero(magia, "livello-massimo-incantesimi")
	for _, slot := range elenco(magia, "slot-incantesimi") {
		if n := intero(slot, "numero-slot"); n > 0 {
			livello := intero(slot, "livello-slot-incantesimo")
			out = append(out, SlotScheda{Livello: livello, Numero: n})
			if livello > massimo {
				massimo = livello
			}
		}
	}
	return out, massimo
}

// classeDelPrivilegio dice da quale classe viene il privilegio in quella
// posizione (quello di una sottoclasse viene dalla classe a cui appartiene).
func (c *calcolo) classeDelPrivilegio(i int) string {
	if origine := c.scheda.Privilegi[i].Origine; origine.Classe != "" {
		return origine.Classe
	}
	return c.scheda.Privilegi[i].Origine.Nome
}

func (s *service) Calcola(ctx context.Context, p Personaggio) (Scheda, error) {
	if strings.TrimSpace(p.Nome) == "" {
		return Scheda{}, errRichiesta("il nome è obbligatorio")
	}
	if len(p.Classi) == 0 {
		return Scheda{}, errRichiesta("la classe è obbligatoria")
	}
	if len(p.Classi) > MaxClassi {
		return Scheda{}, errRichiesta("al massimo %d classi", MaxClassi)
	}
	totale := p.LivelloTotale()
	viste := map[string]bool{}
	for _, cl := range p.Classi {
		if cl.IDClasse == "" {
			return Scheda{}, errRichiesta("la classe è obbligatoria")
		}
		if cl.Livello < 1 {
			return Scheda{}, errRichiesta("ogni classe ha almeno un livello")
		}
		if viste[cl.IDClasse] {
			return Scheda{}, errRichiesta("la classe %q è indicata più di una volta", cl.IDClasse)
		}
		viste[cl.IDClasse] = true
	}
	if totale > 20 {
		return Scheda{}, errRichiesta("il livello complessivo (la somma dei livelli delle classi) sta tra 1 e 20, non %d", totale)
	}
	if err := validaPunteggi(p.Punteggi); err != nil {
		return Scheda{}, err
	}
	if err := validaRuolo(p); err != nil {
		return Scheda{}, err
	}
	if err := validaAumenti("aumenti-background", p.AumentiBackground); err != nil {
		return Scheda{}, err
	}
	if err := validaAumenti("aumenti-caratteristica", p.AumentiCaratteristica); err != nil {
		return Scheda{}, err
	}
	if err := validaRisposte(p.Scelte); err != nil {
		return Scheda{}, err
	}
	for _, a := range append(append([]string{}, p.CompetenzeAbilita...), p.MaestrieAbilita...) {
		trovata := false
		for _, nota := range AbilitaScheda {
			trovata = trovata || strings.EqualFold(nota.Nome, a)
		}
		if !trovata {
			return Scheda{}, errRichiesta("%q non è un'abilità", a)
		}
	}
	tirati := p.PuntiFerita != nil && p.PuntiFerita.Metodo == PuntiFeritaTirati
	if p.PuntiFerita != nil && p.PuntiFerita.Metodo != "" && p.PuntiFerita.Metodo != PuntiFeritaFissi && !tirati {
		return Scheda{}, errRichiesta("punti-ferita: il metodo è %q oppure %q", PuntiFeritaFissi, PuntiFeritaTirati)
	}

	c := nuovoCalcolo(p)
	multiclasse := len(p.Classi) > 1

	// --- le classi
	classi := make([]*classeInUso, 0, len(p.Classi))
	for _, scelta := range p.Classi {
		documento, err := s.leggi(ctx, GenereClasse, scelta.IDClasse, "classe")
		if err != nil {
			return Scheda{}, err
		}
		cl := &classeInUso{scelta: scelta, doc: documento, nome: testo(documento, "nome"), livelli: elenco(documento, "proprietà-di-classe")}
		sort.SliceStable(cl.livelli, func(a, b int) bool {
			return intero(cl.livelli[a], "livello-classe") < intero(cl.livelli[b], "livello-classe")
		})
		for _, l := range cl.livelli {
			if intero(l, "livello-classe") == scelta.Livello {
				cl.riga = l
			}
		}
		if cl.riga == nil {
			return Scheda{}, errRichiesta("la classe %s non ha il livello %d", cl.nome, scelta.Livello)
		}
		if cl.facce, _ = strconv.Atoi(strings.TrimPrefix(testo(documento, "dado-vita"), "d")); cl.facce == 0 {
			return Scheda{}, errRichiesta("la classe %s non ha un dado vita", cl.nome)
		}
		cl.pfPrimo, cl.pfLivello = cl.facce, cl.facce/2+1
		if pf := oggetto(documento, "punti-ferita"); pf != nil {
			if v := intero(pf, "primo-livello"); v > 0 {
				cl.pfPrimo = v
			}
			if v := intero(pf, "per-livello"); v > 0 {
				cl.pfLivello = v
			}
		}
		voce := ClasseScheda{ID: scelta.IDClasse, Nome: cl.nome, Livello: scelta.Livello}
		if scelta.IDSottoclasse != "" {
			if cl.sottoclasse, err = s.leggi(ctx, GenereSottoclasse, scelta.IDSottoclasse, "sottoclasse"); err != nil {
				return Scheda{}, err
			}
			if testo(cl.sottoclasse, "id-classe-associata") != scelta.IDClasse {
				return Scheda{}, errRichiesta("la sottoclasse %s non appartiene alla classe %s", testo(cl.sottoclasse, "nome"), cl.nome)
			}
			voce.Sottoclasse = &Riferimento{ID: scelta.IDSottoclasse, Nome: testo(cl.sottoclasse, "nome")}
		}
		c.scheda.Classi = append(c.scheda.Classi, voce)
		classi = append(classi, cl)
	}
	iniziale := classi[0]

	// il bonus di competenza viene dal livello complessivo
	c.bonus = 2 + (totale-1)/4
	if !multiclasse {
		if b := intero(iniziale.riga, "bonus-competenza"); b != 0 && b != c.bonus {
			c.avviso("la classe %s riporta al livello %d un bonus di competenza di %s, la regola dà %s: vale quello della classe", iniziale.nome, totale, conSegno(b), conSegno(c.bonus))
			c.bonus = b
		}
	}
	c.scheda.BonusCompetenza = c.bonus

	// punteggi: base, aumenti dati dal background, aumenti dei talenti
	var background doc
	var err error
	if p.IDBackground != "" {
		if background, err = s.leggi(ctx, GenereBackground, p.IDBackground, "background"); err != nil {
			return Scheda{}, err
		}
		c.scheda.Background = &Riferimento{ID: p.IDBackground, Nome: testo(background, "nome")}
		ammesse := stringhe(background, "caratteristiche-associate")
		somma := 0
		for _, a := range p.AumentiBackground {
			if !contiene(ammesse, a.Caratteristica) {
				return Scheda{}, errRichiesta("aumenti-background: %s non è tra le caratteristiche del background %s (%s)",
					a.Caratteristica, testo(background, "nome"), strings.Join(ammesse, ", "))
			}
			somma += a.Valore
		}
		if len(p.AumentiBackground) > 0 && somma != 3 {
			return Scheda{}, errRichiesta("aumenti-background: gli aumenti valgono in tutto 3 punti (+2 e +1, oppure +1 a tre caratteristiche), non %d", somma)
		}
		if len(p.AumentiBackground) == 0 {
			c.avviso("mancano gli aumenti di caratteristica del background (+2 e +1, oppure +1 a tre caratteristiche)")
		}
	} else if len(p.AumentiBackground) > 0 {
		return Scheda{}, errRichiesta("aumenti-background: senza un background non ci sono aumenti")
	}
	aumentate := map[string]bool{}
	for _, a := range p.AumentiBackground {
		if aumentate[a.Caratteristica] {
			return Scheda{}, errRichiesta("aumenti-background: %s compare più di una volta", a.Caratteristica)
		}
		aumentate[a.Caratteristica] = true
	}
	for _, a := range append(append([]Aumento{}, p.AumentiBackground...), p.AumentiCaratteristica...) {
		if c.punteggi[a.Caratteristica] += a.Valore; c.punteggi[a.Caratteristica] > 20 {
			c.punteggi[a.Caratteristica] = 20
			c.avviso("%s supererebbe 20 con gli aumenti: resta 20", a.Caratteristica)
		}
	}
	// i prerequisiti: 13 nella caratteristica primaria di ogni classe
	if multiclasse {
		for _, cl := range classi {
			if c.soddisfaPrerequisito(cl.doc) {
				continue
			}
			primarie := oggetto(cl.doc, "caratteristiche-primarie")
			legame := " e "
			if testo(primarie, "combinazione") == "una" {
				legame = " o "
			}
			c.avviso("multiclasse: la classe %s richiede un punteggio di almeno 13 in %s", cl.nome, strings.Join(stringhe(primarie, "elenco"), legame))
		}
	}

	// --- i privilegi di ogni classe e della sua sottoclasse, nell'ordine delle
	// scelte. Classe e sottoclasse si leggono allo stesso modo (6/12/2026):
	// tabella (valori e risorse: per ogni nome vale la riga del livello più
	// alto raggiunto, perché una sottoclasse scrive le sue colonne solo dove
	// cambiano), privilegi dei livelli raggiunti, opzioni da scegliere.
	for _, cl := range classi {
		parti := []parteDiClasse{{
			f:       fonte{tipo: "Classe", id: cl.scelta.IDClasse, nome: cl.nome, classe: cl.nome, idClasse: cl.scelta.IDClasse},
			livelli: cl.livelli, opzioni: elenco(cl.doc, "opzioni-di-classe"),
		}}
		if cl.sottoclasse != nil {
			livelli := elenco(cl.sottoclasse, "proprietà-di-sottoclasse")
			sort.SliceStable(livelli, func(a, b int) bool {
				return intero(livelli[a], "livello-classe") < intero(livelli[b], "livello-classe")
			})
			parti = append(parti, parteDiClasse{
				f:       fonte{tipo: "Sottoclasse", id: cl.scelta.IDSottoclasse, nome: testo(cl.sottoclasse, "nome"), classe: cl.nome, idClasse: cl.scelta.IDClasse},
				livelli: livelli, opzioni: elenco(cl.sottoclasse, "opzioni-di-sottoclasse"),
			})
			if len(livelli) > 0 && intero(livelli[0], "livello-classe") > cl.scelta.Livello {
				c.avviso("la sottoclasse %s dà i suoi privilegi dal livello %d di %s", testo(cl.sottoclasse, "nome"), intero(livelli[0], "livello-classe"), cl.nome)
			}
		}
		// i valori della tabella (Danni dell'Ira, Dado di Arti Marziali) per
		// primi: le formule dei privilegi vi si riferiscono (Formula.valore-di-classe)
		for _, p := range parti {
			c.tabellaDiClasse(p, cl.scelta.Livello, "valori-di-classe")
		}
		for _, p := range parti {
			for _, l := range p.livelli {
				if livello := intero(l, "livello-classe"); livello <= cl.scelta.Livello {
					f := p.f
					f.livello = livello
					c.tratti(f, elenco(l, "tratti-di-classe"))
				}
			}
			// le risorse della tabella dopo i privilegi: la riga della tabella
			// vale su una risorsa omonima scritta nel privilegio
			c.tabellaDiClasse(p, cl.scelta.Livello, "risorse-di-classe")
			// le opzioni (Metamagia, Suppliche occulte, ricette): quante ne
			// spettano al livello della classe, e quelle scelte
			f := p.f
			f.livello = cl.scelta.Livello
			c.opzioniDiClasse(f, p.opzioni, cl.scelta.Livello)
		}
		cl.carIncantatore = c.caratteristicaDellaClasse(cl)
	}
	// i privilegi con lo stesso nome dati da classi diverse: restano tutti in
	// elenco, segnati; l'SRD dà una regola speciale solo a tre casi
	// (Tratto.regola-multiclasse), ed è per quelli che la scheda avvisa
	for _, posizioni := range c.nomiPrivilegi {
		diverse := map[string]bool{}
		for _, i := range posizioni {
			diverse[c.classeDelPrivilegio(i)] = true
		}
		if len(diverse) < 2 {
			continue
		}
		for _, i := range posizioni {
			c.scheda.Privilegi[i].InPiuClassi = true
		}
	}
	var modiCA, classiIncantatrici []string
	for i, p := range c.scheda.Privilegi {
		switch p.RegolaMulticlasse {
		case "Un solo calcolo della classe armatura":
			modiCA = aggiungiUnico(modiCA, fmt.Sprintf("%s (%s)", p.Nome, c.classeDelPrivilegio(i)))
		case "Incantatore multiclasse":
			classiIncantatrici = aggiungiUnico(classiIncantatrici, c.classeDelPrivilegio(i))
		}
	}
	if len(modiCA) > 1 {
		c.avviso("più modi di calcolare la classe armatura: %s. Se ne usa uno alla volta: la scheda prende quello che dà il valore più alto", strings.Join(modiCA, ", "))
	}
	if len(classiIncantatrici) > 1 {
		c.avviso("il privilegio degli incantesimi viene da più classi (%s): gli slot seguono la regola dell'incantatore multiclasse, gli incantesimi si preparano classe per classe", strings.Join(classiIncantatrici, ", "))
	}
	if len(c.attacchiExtra) > 1 {
		c.avviso("Attacco extra viene da più classi: non è cumulativo, valgono %d attacchi per azione", c.attacchiPerAzione)
	}

	c.velocita["Corsa"] += 0
	if p.IDSpecie != "" {
		specie, err := s.leggi(ctx, GenereSpecie, p.IDSpecie, "specie")
		if err != nil {
			return Scheda{}, err
		}
		c.scheda.Specie = &Riferimento{ID: p.IDSpecie, Nome: testo(specie, "nome")}
		c.scheda.Taglia = testo(specie, "taglia")
		for _, v := range elenco(specie, "velocità") {
			valore, _ := numero(v, "valore")
			c.velocita[testo(v, "tipo")] += valore
			if u := testo(v, "unità-di-misura"); u != "" {
				c.unitaVelocita = u
			}
		}
		c.tratti(fonte{tipo: "Specie", id: p.IDSpecie, nome: testo(specie, "nome")}, elenco(specie, "tratti"))
		lignaggi := elenco(specie, "lignaggio")
		if p.IDLignaggio != "" {
			var lignaggio doc
			for _, l := range lignaggi {
				if testo(l, "id") == p.IDLignaggio {
					lignaggio = l
				}
			}
			if lignaggio == nil {
				return Scheda{}, errRichiesta("il lignaggio %q non è della specie %s", p.IDLignaggio, testo(specie, "nome"))
			}
			c.scheda.Lignaggio = &Riferimento{ID: p.IDLignaggio, Nome: testo(lignaggio, "nome")}
			// i tratti di un lignaggio dicono da che livello complessivo
			// valgono in `livello`; i dati precedenti all'esito 59 lo
			// avevano solo nel nome ("Drow (3º livello)")
			var validi []doc
			for _, t := range elenco(lignaggio, "tratti") {
				dal := intero(t, "livello")
				if m := reLivelloNelNome.FindStringSubmatch(testo(t, "nome")); dal == 0 && m != nil {
					dal, _ = strconv.Atoi(m[1])
				}
				if dal > totale {
					continue
				}
				validi = append(validi, t)
			}
			c.tratti(fonte{tipo: "Lignaggio", id: p.IDLignaggio, nome: testo(lignaggio, "nome")}, validi)
		} else if len(lignaggi) > 0 {
			c.avviso("la specie %s ha dei lignaggi: ne va scelto uno", testo(specie, "nome"))
		}
	} else if p.IDLignaggio != "" {
		return Scheda{}, errRichiesta("un lignaggio va indicato insieme alla sua specie")
	}
	idTalenti := append([]string{}, p.Talenti...)
	if background != nil {
		for _, a := range elenco(background, "competenza-abilità") {
			c.competente(testo(a, "abilità"), 1)
		}
		for _, u := range elenco(background, "competenza-utensili") {
			c.strumenti = aggiungiUnico(c.strumenti, testo(u, "id-utensile"))
		}
		if id := testo(background, "id-talento"); id != "" {
			idTalenti = append([]string{id}, idTalenti...)
		}
	}
	// i talenti: quello del background, quelli indicati in `talenti` e quelli
	// dati come risposta a una scelta, che portano con sé il posto che occupano
	talenti := make([]talentoScelto, 0, len(idTalenti)+len(c.talentiDaScelte))
	delBackground := 0
	if background != nil && testo(background, "id-talento") != "" {
		delBackground = 1
	}
	for _, id := range idTalenti {
		talenti = append(talenti, talentoScelto{id: id})
	}
	talenti = append(talenti, c.talentiDaScelte...)
	quanti := map[string]int{}
	for i, scelto := range talenti {
		talento, err := s.catalogo.Leggi(ctx, GenereTalento, scelto.id)
		if err != nil {
			return Scheda{}, err
		}
		if talento == nil {
			return Scheda{}, errRichiesta("talento %q non trovato", scelto.id)
		}
		quanti[scelto.id]++
		if quanti[scelto.id] == 2 && !vero(talento, "ripetibile") {
			c.avviso("talenti: %s è scelto più di una volta e non è ripetibile", testo(talento, "nome"))
		}
		if i >= delBackground {
			c.controllaTalento(talento, scelto, totale)
		}
		c.tratti(fonte{tipo: "Talento", id: scelto.id, nome: testo(talento, "nome")}, elenco(talento, "benefici"))
	}
	// quanti talenti spettano: uno per ogni scelta di talento di classi,
	// sottoclassi e specie; quello del background non si conta
	indicati := len(talenti) - delBackground
	if spettano := len(c.scheda.TalentiSpettanti); spettano != indicati {
		perCategoria := map[string]int{}
		var ordine []string
		for _, t := range c.scheda.TalentiSpettanti {
			if perCategoria[t.Categoria] == 0 {
				ordine = append(ordine, t.Categoria)
			}
			perCategoria[t.Categoria]++
		}
		dettaglio := ""
		for i, categoria := range ordine {
			if i > 0 {
				dettaglio += ", "
			}
			dettaglio += fmt.Sprintf("%d %s", perCategoria[categoria], strings.ToLower(categoria))
		}
		if dettaglio != "" {
			dettaglio = " (" + dettaglio + ")"
		}
		c.avviso("talenti: a questo livello ne spettano %d%s oltre a quello del background, ne sono indicati %d", spettano, dettaglio, indicati)
	}
	// una risposta che non corrisponde a nessuna scelta del personaggio
	for _, r := range p.Scelte {
		if !c.risposteUsate[r.IDScelta] {
			c.avviso("scelte: la risposta a %q non corrisponde a nessuna scelta del personaggio a questo livello", r.IDScelta)
		}
	}

	// --- competenze: la classe iniziale le dà tutte, le altre quelle indicate per il multiclasse
	competenze := oggetto(iniziale.doc, "competenze")
	for _, car := range stringhe(competenze, "tiri-salvezza") {
		c.competenzaTS[car] = true
	}
	competenzeArm := categorieArmature(competenze)
	c.scheda.Competenze.Armi = testo(competenze, "armi")
	// competenze date da privilegi e scelte (es. Ordine divino: Protettore)
	for _, categoria := range c.competenzeExtraArmature {
		if categoria != "" {
			competenzeArm = aggiungiUnico(competenzeArm, categoria)
		}
	}
	if c.armiDaGuerraDa != "" && !c.armiDaGuerra {
		c.armiDaGuerra = true
		c.scheda.Competenze.Armi += "; armi da guerra (" + c.armiDaGuerraDa + ")"
	}
	for _, n := range c.armiExtraNomi {
		c.scheda.Competenze.Armi += "; " + n
	}
	if t := testo(competenze, "strumenti"); t != "" {
		c.strumenti = aggiungiUnico(c.strumenti, t)
	}
	abilitaAttese := intero(oggetto(competenze, "abilità"), "numero-scelte")
	for _, cl := range classi[1:] {
		multi := oggetto(cl.doc, "multiclasse")
		if multi == nil {
			c.avviso("la classe %s non dice che cosa dà come seconda classe: non aggiunge competenze", cl.nome)
			continue
		}
		for _, categoria := range stringhe(multi, "armature") {
			competenzeArm = aggiungiUnico(competenzeArm, categoria)
		}
		if vero(multi, "armi-da-guerra") && !c.armiDaGuerra {
			c.armiDaGuerra = true
			c.scheda.Competenze.Armi += "; armi da guerra (" + cl.nome + ")"
		}
		abilitaAttese += intero(oggetto(multi, "abilità"), "numero-scelte")
		if t := testo(multi, "strumenti"); t != "" {
			c.strumenti = aggiungiUnico(c.strumenti, t)
		}
	}
	for _, a := range p.CompetenzeAbilita {
		c.competente(a, 1)
	}
	for _, a := range p.MaestrieAbilita {
		if c.abilita[chiaveAbilita(a)] == 0 {
			c.avviso("maestria in %s senza la competenza: la maestria la presuppone", a)
		}
		c.competente(a, 2)
	}
	if len(p.CompetenzeAbilita) < abilitaAttese {
		c.avviso("le classi danno %d abilità a scelta: ne sono indicate %d", abilitaAttese, len(p.CompetenzeAbilita))
	}

	// equipaggiamento: può cambiare punteggi, classe armatura, tiri
	armi, armatura, scudo, err := s.equipaggiamento(ctx, c)
	if err != nil {
		return Scheda{}, err
	}

	// --- valori
	for _, car := range Caratteristiche {
		voce := CaratteristicaScheda{Caratteristica: car, Punteggio: c.punteggi[car], Modificatore: c.mod(car),
			CompetenzaTiroSalvezza: c.competenzaTS[car]}
		voce.TiroSalvezza = voce.Modificatore + c.bonusTS[car] + c.bonusTuttiTS
		if voce.CompetenzaTiroSalvezza {
			voce.TiroSalvezza += c.bonus
		}
		c.scheda.Caratteristiche = append(c.scheda.Caratteristiche, voce)
	}
	gradi := []string{"Nessuna", "Competenza", "Maestria"}
	for _, a := range AbilitaScheda {
		grado := c.abilita[chiaveAbilita(a.Nome)]
		valore := c.mod(a.Caratteristica) + grado*c.bonus + c.bonusAbilita[chiaveAbilita(a.Nome)]
		c.scheda.Abilita = append(c.scheda.Abilita, AbilitaCalcolata{Abilita: a.Nome, Caratteristica: a.Caratteristica, Competenza: gradi[grado], Valore: valore})
		if a.Nome == "Percezione" {
			c.scheda.PercezionePassiva = 10 + valore
		}
	}
	c.scheda.Iniziativa = c.mod("Destrezza") + c.iniziativa
	c.scheda.AttacchiPerAzione = c.attacchiPerAzione
	tipiVelocita := make([]string, 0, len(c.velocita))
	for tipo := range c.velocita {
		tipiVelocita = append(tipiVelocita, tipo)
	}
	sort.Slice(tipiVelocita, func(a, b int) bool {
		return tipiVelocita[a] == "Corsa" || (tipiVelocita[b] != "Corsa" && tipiVelocita[a] < tipiVelocita[b])
	})
	c.scheda.Velocita = []VelocitaScheda{}
	for _, tipo := range tipiVelocita {
		if c.velocita[tipo] > 0 {
			c.scheda.Velocita = append(c.scheda.Velocita, VelocitaScheda{Tipo: tipo, Valore: c.velocita[tipo], Unita: c.unitaVelocita})
		}
	}
	if p.IDSpecie == "" {
		c.avviso("senza una specie mancano velocità, taglia e tratti di specie")
	}

	// --- punti ferita: il massimo che il dado dà vale solo al 1º livello complessivo
	costituzione := c.mod("Costituzione")
	pf := PuntiFeritaScheda{Metodo: PuntiFeritaFissi, PerLivello: costituzione + c.pfPerLivello, BonusFisso: c.pfFissi, DadiVitaPerTipo: []DadiVitaTipo{}}
	dadi := 0
	var dadiVita []string
	for i, cl := range classi {
		dadiVita = append(dadiVita, fmt.Sprintf("%dd%d", cl.scelta.Livello, cl.facce))
		tipo := fmt.Sprintf("d%d", cl.facce)
		if i == 0 {
			pf.TipoDadoPrimoLivello = tipo
		}
		if j := slices.IndexFunc(pf.DadiVitaPerTipo, func(d DadiVitaTipo) bool { return d.TipoDiDado == tipo }); j >= 0 {
			pf.DadiVitaPerTipo[j].NumeroDiDadi += cl.scelta.Livello
			pf.DadiVitaPerTipo[j].Classi = append(pf.DadiVitaPerTipo[j].Classi, cl.nome)
		} else {
			pf.DadiVitaPerTipo = append(pf.DadiVitaPerTipo, DadiVitaTipo{TipoDiDado: tipo, NumeroDiDadi: cl.scelta.Livello, Classi: []string{cl.nome}})
		}
		daTirare := cl.scelta.Livello
		if i == 0 {
			dadi += cl.pfPrimo
			daTirare--
		}
		if !tirati {
			dadi += daTirare * cl.pfLivello
			continue
		}
		if len(cl.scelta.TiriDadoVita) != daTirare {
			return Scheda{}, errRichiesta("punti-ferita: per %s servono %d tiri del dado vita, ne sono indicati %d", cl.nome, daTirare, len(cl.scelta.TiriDadoVita))
		}
		for _, t := range cl.scelta.TiriDadoVita {
			if t < 1 || t > cl.facce {
				return Scheda{}, errRichiesta("punti-ferita: un tiro di d%d sta tra 1 e %d", cl.facce, cl.facce)
			}
			dadi += t
		}
	}
	if tirati {
		pf.Metodo = PuntiFeritaTirati
	}
	pf.DadiVita = strings.Join(dadiVita, " + ")
	pf.Massimi = dadi + costituzione*totale + c.pfFissi + c.pfPerLivello*totale
	if pf.Massimi < totale {
		pf.Massimi = totale // almeno 1 punto ferita per livello
	}
	pf.Dettaglio = fmt.Sprintf("dadi vita %d, Costituzione %s × %d livelli", dadi, conSegno(costituzione), totale)
	if extra := c.pfFissi + c.pfPerLivello*totale; extra != 0 {
		pf.Dettaglio += fmt.Sprintf(", tratti e talenti %s", conSegno(extra))
	}
	c.scheda.PuntiFerita = pf

	// --- classe armatura: un solo modo di calcolarla, il migliore
	c.scheda.Competenze.Armature = append(c.scheda.Competenze.Armature, competenzeArm...)
	c.scheda.Competenze.Strumenti = append(c.scheda.Competenze.Strumenti, c.strumenti...)
	ca := ClasseArmaturaScheda{Valore: 10 + c.mod("Destrezza"), Dettaglio: "10 + Destrezza"}
	consenteScudo := true
	if armatura != nil {
		destrezza := 0
		switch armatura.categoria {
		case "Leggera":
			destrezza = c.mod("Destrezza")
		case "Media":
			if destrezza = c.mod("Destrezza"); destrezza > 2 {
				destrezza = 2
			}
		}
		ca.Valore, ca.Dettaglio = armatura.valore+destrezza, armatura.nome
		if armatura.categoria != "Pesante" {
			ca.Dettaglio += " + Destrezza"
			if armatura.categoria == "Media" {
				ca.Dettaglio += " (massimo 2)"
			}
		}
		if !contiene(competenzeArm, armatura.categoria) {
			c.avviso("%s: manca la competenza nelle armature di categoria %s", armatura.nome, armatura.categoria)
		}
		// un'armatura naturale che vale anche con l'armatura indossata, se dà di più
		for _, base := range c.caBasi {
			if !base.ancheConArmatura {
				continue
			}
			valore, dettaglio := base.valore, strconv.Itoa(base.valore)
			for _, car := range base.caratteristiche {
				valore += c.mod(car)
				dettaglio += " + " + car
			}
			if valore > ca.Valore {
				ca.Valore, ca.Dettaglio, consenteScudo = valore, dettaglio+" ("+base.fonte+", migliore di "+armatura.nome+")", base.consenteScudo
			}
		}
	} else {
		for _, base := range c.caBasi {
			valore, dettaglio := base.valore, strconv.Itoa(base.valore)
			for _, car := range base.caratteristiche {
				valore += c.mod(car)
				dettaglio += " + " + car
			}
			if valore > ca.Valore {
				ca.Valore, ca.Dettaglio, consenteScudo = valore, dettaglio+" ("+base.fonte+")", base.consenteScudo
			}
		}
		if len(c.caBasi) > 1 {
			ca.Dettaglio += "; tra più modi di calcolarla ne vale uno solo, il migliore"
		}
	}
	if scudo != nil {
		if consenteScudo {
			ca.Valore += scudo.valore
			ca.Scudo = true
			ca.Dettaglio += " + " + scudo.nome
		}
		if !contiene(competenzeArm, "Scudo") {
			c.avviso("%s: manca la competenza negli scudi", scudo.nome)
		}
	}
	if c.caBonus != 0 {
		ca.Valore += c.caBonus
		ca.Dettaglio += " " + conSegno(c.caBonus)
	}
	c.scheda.ClasseArmatura = ca

	// --- attacchi delle armi impugnate
	fraseArmi := testo(competenze, "armi")
	for _, arma := range armi {
		car := "Forza"
		switch {
		case contiene(arma.proprieta, "Accurata"):
			if c.mod("Destrezza") > c.mod("Forza") {
				car = "Destrezza"
			}
		case arma.tipo == "Distanza":
			car = "Destrezza"
		}
		competente, capita := competenteNellArma(competenze, arma.categoria, arma.proprieta)
		if !capita {
			c.avviso("competenze nelle armi della classe %s non riconosciute (%q): %s è trattata come senza competenza", iniziale.nome, fraseArmi, arma.nome)
		}
		competente = competente || (c.armiDaGuerra && arma.categoria == "Marziale") || c.competenteArmaExtra(arma)
		bonus := c.mod(car) + arma.bonusColpire + c.bonusColpire["Tutti"] + c.bonusColpire["Tutte"] + c.bonusColpire["Arma"] + c.bonusColpire[arma.tipo]
		if competente {
			bonus += c.bonus
		}
		danni := make([]string, 0, len(arma.danno))
		for i, d := range arma.danno {
			parte := fmt.Sprintf("%d%s", intero(d, "numero-dadi"), testo(d, "tipo-dado"))
			if i == 0 {
				if fisso := c.mod(car) + arma.bonusDanno; fisso != 0 {
					parte += " " + conSegno(fisso)
				}
			}
			danni = append(danni, strings.TrimSpace(parte+" "+testo(d, "tipo-danno")))
		}
		// i dadi in più dell'arma magica e dei privilegi (Colpi radiosi)
		danni = append(danni, arma.danniExtra...)
		danni = append(danni, c.danniExtraPer(car, "Arma", arma.tipo)...)
		attacco := AttaccoScheda{Nome: arma.nome, Tipo: "Arma", Bonus: &bonus, Danno: strings.Join(danni, " + "),
			Competente: competente, Note: strings.Join(arma.descrizioni, ", ")}
		// la maestria dell'arma, solo per chi ha la padronanza delle armi (un
		// privilegio «Padronanza d'armi» di classe, sottoclasse, specie o talento)
		if arma.idMaestria != "" && c.padronanzaArmi() {
			m := &MaestriaScheda{ID: arma.idMaestria, Nome: nomeArmaDaID(arma.idMaestria)}
			if d, err := s.catalogo.Leggi(ctx, GenereMaestria, arma.idMaestria); err != nil {
				return Scheda{}, err
			} else if d != nil {
				m.Nome, m.Descrizione = testo(d, "nome"), testo(d, "descrizione")
			}
			if m.Nome != "" {
				m.Nome = strings.ToUpper(m.Nome[:1]) + m.Nome[1:]
			}
			attacco.Maestria = m
		}
		c.scheda.Attacchi = append(c.scheda.Attacchi, attacco)
	}

	// --- colpo senz'armi: ogni creatura lo può fare (esito 88). Regole SRD
	// 2024: competente, danni 1 + Forza contundenti, oppure lotta o spinta;
	// con Arti marziali (monaco, senza armatura né scudo) il dado della
	// tabella di classe e la caratteristica migliore tra Forza e Destrezza
	car := "Forza"
	danno := fmt.Sprintf("%d Contundente", max(1, 1+c.mod("Forza")))
	note := "oppure lotta o spinta: TS su Forza o Destrezza del bersaglio, CD " + fmt.Sprint(8+c.mod("Forza")+c.bonus)
	if dado := c.valoreScheda("Dado di Arti Marziali"); dado != "" && c.haPrivilegio("Arti marziali") && armatura == nil && scudo == nil {
		if c.mod("Destrezza") > c.mod("Forza") {
			car = "Destrezza"
		}
		danno = strings.TrimSpace(dado+" "+conSegno(c.mod(car))) + " Contundente"
		note = "Arti marziali (senza armatura né scudo); " + note
	}
	// «Melee» sono le armi da mischia (TipoArma); il colpo senz'armi ha il suo ambito
	for _, extra := range c.danniExtraPer(car, "Colpo senz'armi") {
		danno += " + " + extra
	}
	bonusSenzArmi := c.mod(car) + c.bonus + c.bonusColpire["Tutti"] + c.bonusColpire["Tutte"]
	c.scheda.Attacchi = append(c.scheda.Attacchi, AttaccoScheda{Nome: "Colpo senz'armi", Tipo: "Colpo senz'armi", Danno: danno, Competente: true, Note: note,
		Bonus: &bonusSenzArmi})

	// attacchi, cure e azioni dei tratti (tratti_azioni.go), a punteggi definitivi
	carClassi := map[string]string{}
	for _, cl := range classi {
		carClassi[cl.scelta.IDClasse] = cl.carIncantatore
	}
	c.attacchiEAzioniDeiTratti(carClassi)

	// --- incantesimi: una sezione per classe, gli slot in comune
	inc := &IncantesimiScheda{Slot: []SlotScheda{}, PerClasse: []IncantesimiClasseScheda{}}
	livelloDaIncantatore, conIncantesimi := 0, 0
	var unica *classeInUso
	for _, cl := range classi {
		magia := oggetto(cl.riga, "incantesimi-di-classe")
		if magia == nil && len(cl.scelta.Incantesimi) == 0 {
			// una classe che non lancia incantesimi ma con una sottoclasse che
			// ne dà di sempre preparati: vanno con quelli dei tratti
			if cl.sottoclasse != nil {
				f := fonte{tipo: "Sottoclasse", id: cl.scelta.IDSottoclasse, nome: testo(cl.sottoclasse, "nome"), classe: cl.nome, idClasse: cl.scelta.IDClasse}
				for _, l := range elenco(cl.sottoclasse, "proprietà-di-sottoclasse") {
					if intero(l, "livello-classe") > cl.scelta.Livello {
						continue
					}
					for _, i := range elenco(l, "incantesimi-di-sottoclasse") {
						if id := testo(i, "id-incantesimo"); id != "" {
							c.incTratti = append(c.incTratti, incantesimoTratto{id: id, f: f, nomeTratto: f.nome, dal: intero(i, "dal-livello")})
						}
					}
				}
			}
			continue
		}
		sezione := IncantesimiClasseScheda{Classe: Riferimento{ID: cl.scelta.IDClasse, Nome: cl.nome}, Elenco: []IncantesimoScheda{},
			Preparati: intero(magia, "incantesimi-preparati"), Trucchetti: intero(magia, "trucchetti-conosciuti")}
		slotClasse, massimo := slotDellaRiga(magia)
		sezione.LivelloMassimo = massimo
		if magia == nil {
			c.avviso("la classe %s al livello %d non lancia incantesimi", cl.nome, cl.scelta.Livello)
		} else {
			switch testo(cl.doc, "progressione-incantesimi") {
			case "completa":
				livelloDaIncantatore += cl.scelta.Livello
				conIncantesimi++
				unica = cl
			case "metà":
				livelloDaIncantatore += (cl.scelta.Livello + 1) / 2
				conIncantesimi++
				unica = cl
			case "terzo":
				// un terzo dei livelli, per difetto (il «quarter-caster»)
				livelloDaIncantatore += cl.scelta.Livello / 3
				conIncantesimi++
				unica = cl
			case "patto":
				inc.SlotDelPatto = slotClasse
				// gli incantesimi di questa classe si lanciano al livello degli
				// slot del patto (attacchi_incantesimi.go)
				c.classePatto = cl.scelta.IDClasse
			default:
				// una classe che non dice come contano i suoi livelli usa i propri slot
				if !multiclasse {
					inc.Slot = slotClasse
				} else {
					c.avviso("la classe %s non dice come i suoi livelli contano per gli slot di un multiclasse: i suoi slot non sono sommati", cl.nome)
				}
			}
		}
		if sezione.Caratteristica = cl.carIncantatore; sezione.Caratteristica != "" {
			modificatore := c.mod(sezione.Caratteristica)
			cd, attacco := 8+c.bonus+modificatore, c.bonus+modificatore
			sezione.Modificatore, sezione.ClasseDifficolta, sezione.BonusAttacco = &modificatore, &cd, &attacco
		} else if magia != nil {
			c.avviso("la classe %s non dice con quale caratteristica lancia incantesimi: CD e bonus di attacco non si calcolano", cl.nome)
		}
		sempre := map[string]bool{}
		ids := []string{}
		if cl.sottoclasse != nil {
			for _, l := range elenco(cl.sottoclasse, "proprietà-di-sottoclasse") {
				if intero(l, "livello-classe") > cl.scelta.Livello {
					continue
				}
				for _, i := range elenco(l, "incantesimi-di-sottoclasse") {
					// la tabella del privilegio: ogni incantesimo dal suo livello di classe
					if intero(i, "dal-livello") > cl.scelta.Livello {
						continue
					}
					if id := testo(i, "id-incantesimo"); id != "" && !sempre[id] {
						sempre[id] = true
						ids = append(ids, id)
					}
				}
			}
		}
		for _, id := range cl.scelta.Incantesimi {
			if !contiene(ids, id) {
				ids = append(ids, id)
			}
		}
		preparati, trucchetti := 0, 0
		for _, id := range ids {
			incantesimo, err := s.catalogo.Leggi(ctx, GenereIncantesimo, id)
			if err != nil {
				return Scheda{}, err
			}
			if incantesimo == nil {
				return Scheda{}, errRichiesta("incantesimo %q non trovato", id)
			}
			voce := IncantesimoScheda{ID: id, Nome: testo(incantesimo, "nome"), Livello: intero(incantesimo, "livello"),
				TempoDiLancio: testo(incantesimo, "tempo-di-lancio"), Gittata: gittataIncantesimo(oggetto(incantesimo, "gittata")),
				Durata:         testo(incantesimo, "durata"),
				Concentrazione: vero(incantesimo, "concentrazione"), Rituale: vero(incantesimo, "rituale"),
				Materiale: contiene(stringhe(incantesimo, "componenti"), "M"), SemprePreparato: sempre[id],
				scuola: testo(incantesimo, "scuola-di-magia"), classi: stringhe(incantesimo, "classi")}
			if voce.SemprePreparato {
				voce.Fonte = testo(cl.sottoclasse, "nome")
			}
			sezione.Elenco = append(sezione.Elenco, voce)
			if voce.SemprePreparato {
				continue
			}
			if voce.Livello == 0 {
				trucchetti++
			} else {
				preparati++
				// ogni classe prepara come se fosse l'unica: conta il suo livello, non gli slot comuni
				if voce.Livello > massimo {
					c.avviso("%s è di %dº livello: la classe %s al livello %d arriva al %dº", voce.Nome, voce.Livello, cl.nome, cl.scelta.Livello, massimo)
				}
			}
			// la lista di una classe: gli incantesimi che la indicano in
			// `classi` e, per una classe di un utente, quelli delle classi di
			// cui usa la lista e quelli che aggiunge (lista-incantesimi)
			listaClasse := oggetto(cl.doc, "lista-incantesimi")
			lista := stringhe(incantesimo, "classi")
			nellaLista := contiene(lista, cl.scelta.IDClasse) || contiene(stringhe(listaClasse, "incantesimi"), id)
			for _, come := range stringhe(listaClasse, "come-classi") {
				nellaLista = nellaLista || contiene(lista, come)
			}
			if (len(lista) > 0 || listaClasse != nil) && !nellaLista {
				c.avviso("%s non è nella lista degli incantesimi della classe %s", voce.Nome, cl.nome)
			}
		}
		if magia != nil && preparati > sezione.Preparati {
			c.avviso("%d incantesimi preparati con %s: al livello %d ne prepara %d", preparati, cl.nome, cl.scelta.Livello, sezione.Preparati)
		}
		if magia != nil && trucchetti > sezione.Trucchetti {
			c.avviso("%d trucchetti di %s: al livello %d ne conosce %d", trucchetti, cl.nome, cl.scelta.Livello, sezione.Trucchetti)
		}
		sort.SliceStable(sezione.Elenco, func(a, b int) bool {
			if sezione.Elenco[a].Livello != sezione.Elenco[b].Livello {
				return sezione.Elenco[a].Livello < sezione.Elenco[b].Livello
			}
			return sezione.Elenco[a].Nome < sezione.Elenco[b].Nome
		})
		inc.PerClasse = append(inc.PerClasse, sezione)
	}
	switch {
	case conIncantesimi == 1:
		// il privilegio Incantesimi da una sola classe: valgono le regole di quella classe
		inc.Slot, _ = slotDellaRiga(oggetto(unica.riga, "incantesimi-di-classe"))
	case conIncantesimi > 1:
		inc.LivelloDaIncantatore = livelloDaIncantatore
		if inc.Slot, err = s.slotMulticlasse(ctx, livelloDaIncantatore); err != nil {
			return Scheda{}, err
		}
	}
	// gli incantesimi dei tratti: specie, lignaggi, talenti, privilegi di
	// classe e sottoclasse (incantesimi_tratti.go)
	if inc, err = s.incantesimiDeiTratti(ctx, c, inc); err != nil {
		return Scheda{}, err
	}
	// gli incantesimi che fanno danni (della scheda e degli oggetti in uso) tra gli attacchi
	if err = s.attacchiDegliIncantesimi(ctx, c, inc); err != nil {
		return Scheda{}, err
	}
	// modifiche agli incantesimi, soglia di critico negli attacchi, effetti
	// collegati che il personaggio non ha (effetti_estesi.go)
	c.applicaModificheIncantesimi(inc)
	c.applicaCritico()
	c.controllaAttivazioni()
	if inc != nil && (len(inc.PerClasse) > 0 || len(inc.DaTratti) > 0) {
		c.scheda.Incantesimi = inc
	}

	for _, lingua := range p.Lingue {
		c.scheda.Lingue = voce(c.scheda.Lingue, lingua, fonte{tipo: "Personaggio", nome: "scelta del giocatore"})
	}
	return c.scheda, nil
}
