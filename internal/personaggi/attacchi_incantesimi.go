package personaggi

import (
	"context"
	"fmt"
	"strings"
)

// Gli attacchi degli incantesimi e degli oggetti magici (richiesta
// dell'utente del 26/11/2026): nella sezione Attacchi della scheda, accanto
// ad armi e colpo senz'armi, vanno
//   - gli incantesimi della scheda (di classe, sottoclasse, specie, lignaggio,
//     talenti) che fanno danni con un tiro per colpire, un colpo automatico o
//     un tiro salvezza, con bonus e CD della loro fonte;
//   - gli incantesimi che lanciano gli oggetti magici in uso (e in sintonia,
//     se la richiedono), con la CD dell'oggetto quando la indica.
// I danni vengono da effetto-incantesimo: per i trucchetti il gruppo del
// livello del personaggio, per gli altri quello dello slot più basso.
// Cure ed effetti senza danni non sono attacchi.

type incantesimoOggetto struct {
	id, oggetto, nota string
	cd                *int // la CD indicata dall'oggetto
	cariche           *int // cariche da spendere (0: senza cariche)
	haCariche         bool // l'oggetto ha cariche, anche se l'effetto non dice quante
}

// fonteIncantesimi: bonus e CD con cui si lanciano gli incantesimi di una
// sezione della scheda.
type fonteIncantesimi struct {
	nome             string
	mod, cd, attacco *int
	patto            int // livello degli slot del patto, per la classe che li ha
}

// effettoDanni: il primo effetto di un incantesimo che fa danni.
type effettoDanni struct {
	tsCaratteristica string // vuoto per un attacco
	alSuccesso       string
	automatico       bool
	danni            []doc
	ripetizione      int
	altri            bool // l'incantesimo ha altri effetti con danni
}

func (s *service) attacchiDegliIncantesimi(ctx context.Context, c *calcolo, inc *IncantesimiScheda) error {
	visti := map[string]bool{}
	var migliore *fonteIncantesimi
	aggiungi := func(f fonteIncantesimi, voce IncantesimoScheda) error {
		if migliore == nil && f.cd != nil {
			ff := f
			migliore = &ff
		}
		if visti[voce.ID] {
			return nil
		}
		visti[voce.ID] = true
		incantesimo, err := s.catalogo.Leggi(ctx, GenereIncantesimo, voce.ID)
		if err != nil || incantesimo == nil {
			return err
		}
		// la classe del patto (warlock) lancia ogni incantesimo con gli slot
		// del patto, tutti dello stesso livello: danni di quel livello
		livelloSlot := 0
		if voce.Livello > 0 && f.patto > 0 && voce.SenzaSlot == "" {
			livelloSlot = f.patto
		}
		e := effettoConDanni(incantesimo, c.p.LivelloTotale(), livelloSlot)
		if e == nil {
			return nil
		}
		uso := "a volontà"
		switch {
		case voce.Livello > 0 && livelloSlot > 0:
			uso = fmt.Sprintf("slot del patto (%dº livello)", livelloSlot)
		case voce.Livello > 0:
			uso = fmt.Sprintf("slot di %dº livello", voce.Livello)
			if voce.SenzaSlot != "" {
				uso += " o " + voce.SenzaSlot
			}
		}
		fonte := f.nome
		if voce.Fonte != "" && voce.Fonte != f.nome {
			fonte += " · " + voce.Fonte
		}
		c.scheda.Attacchi = append(c.scheda.Attacchi, attaccoDaEffetto(voce.Nome, "Incantesimo", fonte, voce.Livello,
			gittataIncantesimo(oggetto(incantesimo, "gittata")), uso, e, f.mod, f.cd, f.attacco, ""))
		return nil
	}
	if inc != nil {
		pattoMax := 0
		for _, sl := range inc.SlotDelPatto {
			pattoMax = max(pattoMax, sl.Livello)
		}
		for _, sez := range inc.PerClasse {
			f := fonteIncantesimi{nome: sez.Classe.Nome, mod: sez.Modificatore, cd: sez.ClasseDifficolta, attacco: sez.BonusAttacco}
			if sez.Classe.ID == c.classePatto {
				f.patto = pattoMax
			}
			for _, voce := range sez.Elenco {
				if err := aggiungi(f, voce); err != nil {
					return err
				}
			}
		}
		for _, sez := range inc.DaTratti {
			f := fonteIncantesimi{nome: sez.Fonte.Nome, mod: sez.Modificatore, cd: sez.ClasseDifficolta, attacco: sez.BonusAttacco}
			for _, voce := range sez.Elenco {
				if err := aggiungi(f, voce); err != nil {
					return err
				}
			}
		}
	}

	// gli oggetti: la CD dell'oggetto se la indica, altrimenti quella del
	// personaggio (la prima fonte che ce l'ha); il bonus del tiro per colpire
	// è quello del personaggio, o se non ne ha si ricava dalla CD dell'oggetto
	for _, io := range c.incOggetti {
		incantesimo, err := s.catalogo.Leggi(ctx, GenereIncantesimo, io.id)
		if err != nil {
			return err
		}
		if incantesimo == nil {
			c.avviso("%s: incantesimo %q non trovato", io.oggetto, io.id)
			continue
		}
		e := effettoConDanni(incantesimo, c.p.LivelloTotale(), 0)
		if e == nil {
			continue
		}
		var mod, cd, attacco *int
		note := []string{}
		if migliore != nil {
			mod, cd, attacco = migliore.mod, migliore.cd, migliore.attacco
		}
		if io.cd != nil {
			cd = io.cd
			if attacco == nil && e.tsCaratteristica == "" && !e.automatico {
				a := *io.cd - 8
				attacco = &a
				note = append(note, "bonus per colpire ricavato dalla CD dell'oggetto")
			}
		}
		uso := ""
		switch {
		case io.cariche != nil && *io.cariche == 0:
			uso = "senza cariche"
		case io.cariche != nil && *io.cariche == 1:
			uso = "1 carica"
		case io.cariche != nil:
			uso = fmt.Sprintf("%d cariche", *io.cariche)
		case io.haCariche:
			uso = "cariche dell'oggetto"
		}
		if io.nota != "" {
			note = append([]string{io.nota}, note...)
		}
		c.scheda.Attacchi = append(c.scheda.Attacchi, attaccoDaEffetto(testo(incantesimo, "nome"), "Oggetto magico", io.oggetto,
			intero(incantesimo, "livello"), gittataIncantesimo(oggetto(incantesimo, "gittata")), uso, e, mod, cd, attacco, strings.Join(note, "; ")))
	}
	return nil
}

// effettoConDanni sceglie il gruppo di effetti (livello del personaggio per i
// trucchetti, slot più basso per gli altri) e ne restituisce il primo effetto
// con danni; nil se l'incantesimo non ne fa.
func effettoConDanni(incantesimo doc, livelloPG, livelloSlot int) *effettoDanni {
	gruppi := elenco(incantesimo, "effetto-incantesimo")
	if len(gruppi) == 0 {
		return nil
	}
	livelloInc := intero(incantesimo, "livello")
	// lanciato con uno slot più alto (gli slot del patto): il gruppo di quel
	// livello, o il più alto che non lo supera
	if livelloSlot > livelloInc {
		livelloInc = livelloSlot
		migliore := -1
		var scelto doc
		for _, g := range gruppi {
			sl := oggetto(g, "slot-o-livello-incantesimo")
			if v := intero(sl, "valore"); testo(sl, "indicatore") != "livello personaggio" && v <= livelloSlot && v > migliore {
				scelto, migliore = g, v
			}
		}
		if scelto != nil {
			return primoEffettoConDanni(scelto)
		}
	}
	// trucchetti: il gruppo con il livello del personaggio più alto raggiunto;
	// gli altri: quello dello slot dell'incantesimo, o il più basso che c'è
	var perLivello, perSlot, piuBasso doc
	livMigliore, slotMinimo := -1, 99
	for _, g := range gruppi {
		sl := oggetto(g, "slot-o-livello-incantesimo")
		v := intero(sl, "valore")
		if testo(sl, "indicatore") == "livello personaggio" {
			if v <= livelloPG && v > livMigliore {
				perLivello, livMigliore = g, v
			}
			continue
		}
		if v == livelloInc && perSlot == nil {
			perSlot = g
		}
		if v < slotMinimo {
			piuBasso, slotMinimo = g, v
		}
	}
	scelto := gruppi[0]
	switch {
	case perLivello != nil:
		scelto = perLivello
	case perSlot != nil:
		scelto = perSlot
	case piuBasso != nil:
		scelto = piuBasso
	}
	return primoEffettoConDanni(scelto)
}

// primoEffettoConDanni: il primo effetto di un gruppo che fa danni (attacco
// o tiro salvezza), con la ripetizione del gruppo; nil se non ce n'è.
func primoEffettoConDanni(scelto doc) *effettoDanni {
	var trovato *effettoDanni
	for _, e := range elenco(scelto, "effetti") {
		var x effettoDanni
		switch testo(e, "tipo-effetto-spell") {
		case "attacco":
			x = effettoDanni{automatico: vero(e, "colpisce-automaticamente"), danni: elenco(e, "effetto-attacco")}
		case "tiro-salvezza":
			x = effettoDanni{tsCaratteristica: testo(e, "tiro-salvezza"), alSuccesso: testo(e, "danni-al-successo"),
				danni: elenco(oggetto(e, "fallimento"), "effetto")}
		default:
			continue
		}
		// solo le voci con dadi o un valore fisso: Sonno ha nel fallimento
		// una condizione, non danni
		conDanni := x.danni[:0:0]
		for _, d := range x.danni {
			if intero(d, "numero-di-dadi") > 0 || intero(d, "bonus") != 0 {
				conDanni = append(conDanni, d)
			}
		}
		if x.danni = conDanni; len(x.danni) == 0 {
			continue
		}
		if trovato != nil {
			trovato.altri = true
			break
		}
		x.ripetizione = intero(scelto, "ripetizione-effetto")
		trovato = &x
	}
	return trovato
}

// testoDanni: "1d8 Freddo", "1d4 +1 Forza", "8d6 Fuoco"; con
// caratteristica-associata "Incantatore" si aggiunge il modificatore.
func testoDanni(danni []doc, mod *int) string {
	parti := []string{}
	for _, d := range danni {
		parte := ""
		if n, dado := intero(d, "numero-di-dadi"), testo(d, "tipo-di-dado"); n > 0 && dado != "" {
			parte = fmt.Sprintf("%d%s", n, dado)
		}
		fisso := intero(d, "bonus")
		if testo(d, "caratteristica-associata") == "Incantatore" && mod != nil {
			fisso += *mod
		}
		if fisso != 0 {
			if parte == "" {
				parte = fmt.Sprint(fisso)
			} else {
				parte += " " + conSegno(fisso)
			}
		}
		tipi := []string{}
		for _, t := range elenco(d, "tipo-di-danno") {
			if nome := testo(t, "tipo-di-danno"); nome != "" {
				tipi = append(tipi, nome)
			}
		}
		parti = append(parti, strings.TrimSpace(parte+" "+strings.Join(tipi, " o ")))
	}
	return strings.Join(parti, " + ")
}

func attaccoDaEffetto(nome, tipo, fonte string, livello int, gittata, uso string, e *effettoDanni, mod, cd, attacco *int, nota string) AttaccoScheda {
	l := livello
	a := AttaccoScheda{Nome: nome, Tipo: tipo, Danno: testoDanni(e.danni, mod), Competente: true, Fonte: fonte, Livello: &l, Gittata: gittata, Uso: uso}
	note := []string{}
	switch {
	case e.tsCaratteristica != "":
		a.TiroSalvezza = &TiroSalvezzaScheda{Caratteristica: e.tsCaratteristica, ClasseDifficolta: cd, AlSuccesso: e.alSuccesso}
		if cd == nil {
			note = append(note, "CD da calcolare: manca la caratteristica da incantatore")
		}
	case e.automatico:
		note = append(note, "colpisce automaticamente")
	default:
		a.Bonus = attacco
		if attacco == nil {
			note = append(note, "bonus da calcolare: manca la caratteristica da incantatore")
		}
	}
	if e.ripetizione > 1 {
		note = append(note, fmt.Sprintf("%d volte (dardi o raggi, anche su bersagli diversi)", e.ripetizione))
	}
	if e.altri {
		note = append(note, "altri danni: vedi l'incantesimo")
	}
	if nota != "" {
		note = append(note, nota)
	}
	a.Note = strings.Join(note, "; ")
	return a
}
