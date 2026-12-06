package personaggi

import (
	"context"
	"sort"
	"strings"
)

// Gli incantesimi che danno i tratti (richiesta dell'utente del 25/11/2026):
// i trucchetti e gli incantesimi di specie e lignaggi, quelli dei talenti
// (Iniziato alla magia), quelli dei privilegi di classe e sottoclasse (le
// terre del Circolo della Terra). Vengono dai riferimenti del tratto
// (Tratto.incantesimi), dalle opzioni scelte (OpzioneScelta.incantesimi) e
// dalle scelte di categoria "Incantesimo"; valgono dal livello indicato
// (dal-livello: di classe per classe e sottoclasse, del personaggio per il
// resto) e sono sempre preparati. Quelli dei privilegi di classe e
// sottoclasse vanno nella sezione della classe; gli altri in una sezione per
// fonte (specie con il lignaggio, ogni talento), con la caratteristica scelta
// nella scelta "Caratteristica da incantatore" della stessa fonte.

// CategoriaCaratteristicaIncantatore: la scelta della caratteristica con cui
// si lanciano gli incantesimi di una fonte; a differenza di "Caratteristica"
// non dà +1
const CategoriaCaratteristicaIncantatore = "Caratteristica da incantatore"

type incantesimoTratto struct {
	id, nome   string
	risorsa    string // consumo-risorsa: si lancia senza slot spendendo questa risorsa
	dal        int
	f          fonte
	tratto     string // id del tratto
	nomeTratto string
	scelto     bool // dalla risposta a una scelta (non un incantesimo fisso del tratto)
	filtro     doc  // filtro-incantesimi della scelta, per controllare la risposta
}

// famigliaFonte raggruppa le fonti che condividono la caratteristica da
// incantatore e la sezione: la specie con il suo lignaggio, ogni talento,
// la classe con la sua sottoclasse.
func famigliaFonte(f fonte) string {
	switch f.tipo {
	case "Specie", "Lignaggio":
		return "specie"
	case "Classe", "Sottoclasse":
		return "classe:" + f.idClasse
	}
	return f.tipo + ":" + f.id
}

// incantesimiDelTratto registra i riferimenti a incantesimi di un tratto (o di
// un'opzione scelta).
func (c *calcolo) incantesimiDelTratto(f fonte, t doc, rif []doc) {
	for _, r := range rif {
		id := testo(r, "id-incantesimo")
		if id == "" {
			c.avviso("%s: l'incantesimo %q non è nel catalogo", testo(t, "nome"), testo(r, "nome"))
			continue
		}
		c.incTratti = append(c.incTratti, incantesimoTratto{id: id, nome: testo(r, "nome"), risorsa: testo(oggetto(r, "consumo-risorsa"), "nome-risorsa"),
			dal: intero(r, "dal-livello"), f: f, tratto: testo(t, "id"), nomeTratto: testo(t, "nome")})
	}
}

// incantesimoScelto registra la risposta a una scelta di categoria
// "Incantesimo"; con sostituisce-incantesimi toglie quelli fissi del tratto.
func (c *calcolo) incantesimoScelto(f fonte, t doc, s doc, id string) {
	if vero(s, "sostituisce-incantesimi") {
		tenuti := c.incTratti[:0]
		for _, x := range c.incTratti {
			if x.tratto != testo(t, "id") || x.scelto {
				tenuti = append(tenuti, x)
			}
		}
		c.incTratti = tenuti
	}
	c.incTratti = append(c.incTratti, incantesimoTratto{id: id, f: f, tratto: testo(t, "id"), nomeTratto: testo(t, "nome"), scelto: true,
		filtro: oggetto(s, "filtro-incantesimi"), risorsa: testo(oggetto(s, "consumo-risorsa"), "nome-risorsa")})
}

// livelloPer: il livello che conta per dal-livello (della classe per i
// privilegi di classe e sottoclasse, del personaggio per gli altri)
func (c *calcolo) livelloPer(f fonte) int {
	if (f.tipo == "Classe" || f.tipo == "Sottoclasse") && f.idClasse != "" {
		for _, cl := range c.p.Classi {
			if cl.IDClasse == f.idClasse {
				return cl.Livello
			}
		}
	}
	return c.p.LivelloTotale()
}

// incantesimiDeiTratti mette in scheda gli incantesimi dei tratti: nella
// sezione della classe quelli di classe e sottoclasse (creandola se la
// classe non lancia incantesimi), in DaTratti gli altri. Restituisce la
// sezione degli incantesimi aggiornata (nil se non ce n'è nessuno).
func (s *service) incantesimiDeiTratti(ctx context.Context, c *calcolo, inc *IncantesimiScheda) (*IncantesimiScheda, error) {
	if len(c.incTratti) == 0 {
		return inc, nil
	}
	if inc == nil {
		inc = &IncantesimiScheda{Slot: []SlotScheda{}, PerClasse: []IncantesimiClasseScheda{}}
	}
	visti := map[string]bool{}
	perFonte := map[string]*IncantesimiFonteScheda{}
	var ordine []string
	for _, x := range c.incTratti {
		if x.dal > 0 && c.livelloPer(x.f) < x.dal {
			continue
		}
		famiglia := famigliaFonte(x.f)
		// le risposte alle scelte si controllano anche se l'incantesimo c'è già
		// (un trucchetto scelto al posto dell'incantesimo di 1º livello)
		if visti[famiglia+"|"+x.id] && x.filtro == nil {
			continue
		}
		incantesimo, err := s.catalogo.Leggi(ctx, GenereIncantesimo, x.id)
		if err != nil {
			return nil, err
		}
		if incantesimo == nil {
			c.avviso("%s: incantesimo %q non trovato", x.nomeTratto, x.id)
			continue
		}
		if x.filtro != nil {
			if liv, ok := numero(x.filtro, "livello"); ok && intero(incantesimo, "livello") != int(liv) {
				c.avviso("%s: %s è di %dº livello, la scelta ne chiede uno di %dº", x.nomeTratto, testo(incantesimo, "nome"), intero(incantesimo, "livello"), int(liv))
			}
			if liste := stringhe(x.filtro, "classi"); len(liste) > 0 {
				dellaLista := false
				for _, cl := range liste {
					dellaLista = dellaLista || contiene(stringhe(incantesimo, "classi"), cl)
				}
				if !dellaLista {
					c.avviso("%s: %s non è nelle liste %s", x.nomeTratto, testo(incantesimo, "nome"), strings.Join(liste, ", "))
				}
			}
		}
		if visti[famiglia+"|"+x.id] {
			if x.scelto {
				c.avviso("%s: %s è già tra gli incantesimi di questa fonte, ne va scelto un altro", x.nomeTratto, testo(incantesimo, "nome"))
			}
			continue
		}
		visti[famiglia+"|"+x.id] = true
		voce := IncantesimoScheda{ID: x.id, Nome: testo(incantesimo, "nome"), Livello: intero(incantesimo, "livello"),
			TempoDiLancio: testo(incantesimo, "tempo-di-lancio"), Gittata: gittataIncantesimo(oggetto(incantesimo, "gittata")),
			Durata:         testo(incantesimo, "durata"),
			Concentrazione: vero(incantesimo, "concentrazione"), Rituale: vero(incantesimo, "rituale"),
			Materiale: contiene(stringhe(incantesimo, "componenti"), "M"), SemprePreparato: true, Fonte: x.nomeTratto, SenzaSlot: x.risorsa,
			scuola: testo(incantesimo, "scuola-di-magia"), classi: stringhe(incantesimo, "classi")}

		if strings.HasPrefix(famiglia, "classe:") {
			// nella sezione della classe; una classe che non lancia incantesimi
			// ne riceve una con la caratteristica della scelta, se c'è
			i := -1
			for j, sez := range inc.PerClasse {
				if sez.Classe.ID == x.f.idClasse {
					i = j
				}
			}
			if i < 0 {
				sez := IncantesimiClasseScheda{Classe: Riferimento{ID: x.f.idClasse, Nome: x.f.classe}, Elenco: []IncantesimoScheda{}}
				if car := c.carIncantatore[famiglia]; car != "" {
					c.conCaratteristica(car, &sez.Caratteristica, &sez.Modificatore, &sez.ClasseDifficolta, &sez.BonusAttacco)
				}
				inc.PerClasse = append(inc.PerClasse, sez)
				i = len(inc.PerClasse) - 1
			}
			sez := &inc.PerClasse[i]
			gia := false
			for k, v := range sez.Elenco {
				if v.ID == x.id {
					sez.Elenco[k].SemprePreparato, sez.Elenco[k].Fonte = true, voce.Fonte
					// il lancio senza slot del tratto vale anche per l'incantesimo
					// che c'era già (Richiama drago degli Incantesimi draconici,
					// Marchio del cacciatore preparato dal ranger)
					if voce.SenzaSlot != "" {
						sez.Elenco[k].SenzaSlot = voce.SenzaSlot
					}
					gia = true
				}
			}
			if !gia {
				sez.Elenco = append(sez.Elenco, voce)
			}
			ordinaIncantesimi(sez.Elenco)
			continue
		}

		sez := perFonte[famiglia]
		if sez == nil {
			origine := x.f.origine()
			if x.f.tipo == "Lignaggio" {
				// la sezione è della specie, con il lignaggio nel nome
				origine = Origine{Tipo: "Specie", ID: c.p.IDSpecie, Nome: x.f.nome}
			}
			sez = &IncantesimiFonteScheda{Fonte: origine, Elenco: []IncantesimoScheda{}}
			perFonte[famiglia] = sez
			ordine = append(ordine, famiglia)
		}
		sez.Elenco = append(sez.Elenco, voce)
	}
	for _, famiglia := range ordine {
		sez := perFonte[famiglia]
		if car := c.carIncantatore[famiglia]; car != "" {
			c.conCaratteristica(car, &sez.Caratteristica, &sez.Modificatore, &sez.ClasseDifficolta, &sez.BonusAttacco)
		} else {
			c.avviso("incantesimi di %s: manca la scelta della caratteristica da incantatore (Intelligenza, Saggezza o Carisma), CD e attacco non si calcolano", sez.Fonte.Nome)
		}
		ordinaIncantesimi(sez.Elenco)
		inc.DaTratti = append(inc.DaTratti, *sez)
	}
	if len(inc.PerClasse) == 0 && len(inc.DaTratti) == 0 {
		return nil, nil
	}
	return inc, nil
}

func (c *calcolo) conCaratteristica(car string, nome *string, mod, cd, attacco **int) {
	m := c.mod(car)
	d, a := 8+c.bonus+m, c.bonus+m
	*nome, *mod, *cd, *attacco = car, &m, &d, &a
}

func ordinaIncantesimi(l []IncantesimoScheda) {
	sort.SliceStable(l, func(a, b int) bool {
		if l[a].Livello != l[b].Livello {
			return l[a].Livello < l[b].Livello
		}
		return l[a].Nome < l[b].Nome
	})
}
