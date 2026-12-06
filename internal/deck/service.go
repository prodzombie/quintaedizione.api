package deck

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"quintaedizione.api/internal/contenuti"
	"quintaedizione.api/internal/incantesimi"
)

// LettoreIncantesimi legge un incantesimo del catalogo per id.
type LettoreIncantesimi interface {
	GetByID(ctx context.Context, id string) (*incantesimi.Incantesimo, error)
}

// ArchivioContenuti è la parte dell'archivio dei contenuti che serve ai mazzi.
type ArchivioContenuti interface {
	Leggi(ctx context.Context, chi contenuti.Chiamante, id string) (contenuti.Contenuto, error)
	Elenca(ctx context.Context, chi contenuti.Chiamante, f contenuti.Filtri) (contenuti.Elenco, error)
}

type service struct {
	repo     Repository
	catalogo LettoreIncantesimi
	archivio ArchivioContenuti
}

func NewService(repo Repository, catalogo LettoreIncantesimi, archivio ArchivioContenuti) Service {
	return &service{repo: repo, catalogo: catalogo, archivio: archivio}
}

// èContenuto dice se un id è quello di un contenuto dell'archivio.
func èContenuto(id string) bool { return strings.HasPrefix(id, "cu-") }

// classeAmmette dice se la classe, a quel livello, può avere un incantesimo
// di quel livello: la regola degli slot dell'SRD.
func classeAmmette(c ClasseRiconosciuta, livelloIncantesimo int, tutti bool) bool {
	if tutti {
		return true
	}
	if livelloIncantesimo == 0 {
		return c.Trucchetti
	}
	return c.LivelloMassimoIncantesimi != nil && livelloIncantesimo <= *c.LivelloMassimoIncantesimi
}

// sottoclasseUtente legge una sottoclasse creata da un utente, se chi chiama
// (indicato dal contesto) può vederla: la classe a cui appartiene e gli
// incantesimi sempre preparati fino al livello indicato. ok è false se non
// esiste o non è visibile.
func (s *service) sottoclasseUtente(ctx context.Context, id string, livello int) (nome, idClasse string, sempre []string, ok bool, err error) {
	chi, _ := contenuti.ChiamanteDa(ctx)
	c, err := s.archivio.Leggi(ctx, chi, id)
	if errors.Is(err, contenuti.ErrNonTrovato) {
		return "", "", nil, false, nil
	}
	if err != nil {
		return "", "", nil, false, err
	}
	var dati struct {
		IDClasse string `json:"id-classe-associata"`
		Livelli  []struct {
			Livello     int `json:"livello-classe"`
			Incantesimi []struct {
				ID string `json:"id-incantesimo"`
			} `json:"incantesimi-di-sottoclasse"`
		} `json:"proprietà-di-sottoclasse"`
	}
	if c.Tipo != TipoSottoclasse || json.Unmarshal(c.Dati, &dati) != nil {
		return "", "", nil, false, nil
	}
	for _, l := range dati.Livelli {
		if l.Livello > livello {
			continue
		}
		for _, i := range l.Incantesimi {
			sempre = append(sempre, i.ID)
		}
	}
	return c.Nome, dati.IDClasse, sempre, true, nil
}

// classeUtente legge una classe creata da un utente, se chi chiama (indicato
// dal contesto) può vederla: a quel livello ha trucchetti e slot fino a che
// livello, e qual è la sua lista di incantesimi. ok è false se non esiste o
// non è visibile.
func (s *service) classeUtente(ctx context.Context, id string, livello int) (c ClasseRiconosciuta, ok bool, err error) {
	chi, _ := contenuti.ChiamanteDa(ctx)
	contenuto, err := s.archivio.Leggi(ctx, chi, id)
	if errors.Is(err, contenuti.ErrNonTrovato) {
		return c, false, nil
	}
	if err != nil {
		return c, false, err
	}
	var dati struct {
		Lista struct {
			Come        []string `json:"come-classi"`
			Incantesimi []string `json:"incantesimi"`
		} `json:"lista-incantesimi"`
		Livelli []struct {
			Livello     int `json:"livello-classe"`
			Incantesimi *struct {
				Trucchetti int `json:"trucchetti-conosciuti"`
				Slot       []struct {
					Numero  int `json:"numero-slot"`
					Livello int `json:"livello-slot-incantesimo"`
				} `json:"slot-incantesimi"`
			} `json:"incantesimi-di-classe"`
		} `json:"proprietà-di-classe"`
	}
	if contenuto.Tipo != TipoClasse || json.Unmarshal(contenuto.Dati, &dati) != nil {
		return c, false, nil
	}
	c = ClasseRiconosciuta{IDClasse: id, Nome: contenuto.Nome, Livello: livello, comeClassi: dati.Lista.Come, aggiunti: dati.Lista.Incantesimi}
	for _, l := range dati.Livelli {
		if l.Livello != livello || l.Incantesimi == nil {
			continue
		}
		c.Trucchetti = l.Incantesimi.Trucchetti > 0
		massimo := 0
		for _, slot := range l.Incantesimi.Slot {
			if slot.Numero > 0 && slot.Livello > massimo {
				massimo = slot.Livello
			}
		}
		if massimo > 0 {
			c.LivelloMassimoIncantesimi = &massimo
		}
	}
	return c, true, nil
}

// riconosci controlla le classi della richiesta sul catalogo. La sottoclasse
// può essere del catalogo oppure un contenuto di tipo sottoclasse visibile a
// chi chiama, che il contesto deve indicare (contenuti.ConChiamante).
func (s *service) riconosci(ctx context.Context, scelte []ClasseScelta) ([]ClasseRiconosciuta, error) {
	if len(scelte) > MaxClassi {
		return nil, errRichiesta("al massimo %d classi", MaxClassi)
	}
	viste := map[string]bool{}
	out := make([]ClasseRiconosciuta, 0, len(scelte))
	for _, scelta := range scelte {
		if scelta.IDClasse == "" {
			return nil, errRichiesta("id-classe mancante")
		}
		if scelta.Livello < 1 || scelta.Livello > 20 {
			return nil, errRichiesta("il livello della classe %q deve essere tra 1 e 20", scelta.IDClasse)
		}
		if viste[scelta.IDClasse] {
			return nil, errRichiesta("la classe %q è indicata più di una volta", scelta.IDClasse)
		}
		viste[scelta.IDClasse] = true
		var c ClasseRiconosciuta
		if èContenuto(scelta.IDClasse) {
			// la classe di un utente: slot e lista vengono dal suo contenuto
			letta, ok, err := s.classeUtente(ctx, scelta.IDClasse, scelta.Livello)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, errRichiesta("classe %q non trovata", scelta.IDClasse)
			}
			c = letta
		} else {
			slot, err := s.repo.SlotClasse(ctx, scelta.IDClasse, scelta.Livello)
			if err != nil {
				return nil, err
			}
			if slot == nil {
				return nil, errRichiesta("classe %q non trovata", scelta.IDClasse)
			}
			c = ClasseRiconosciuta{IDClasse: scelta.IDClasse, Nome: slot.Nome, Livello: scelta.Livello, Trucchetti: slot.Trucchetti}
			if slot.LivelloMassimo > 0 {
				massimo := slot.LivelloMassimo
				c.LivelloMassimoIncantesimi = &massimo
			}
		}
		if èContenuto(scelta.IDSottoclasse) {
			nome, idClasse, sempre, ok, err := s.sottoclasseUtente(ctx, scelta.IDSottoclasse, scelta.Livello)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, errRichiesta("sottoclasse %q non trovata", scelta.IDSottoclasse)
			}
			if idClasse != scelta.IDClasse {
				return nil, errRichiesta("la sottoclasse %q non appartiene alla classe %q", scelta.IDSottoclasse, scelta.IDClasse)
			}
			c.IDSottoclasse, c.NomeSottoclasse, c.sempreDiSottoclasse = scelta.IDSottoclasse, nome, sempre
		} else if scelta.IDSottoclasse != "" {
			sotto, err := s.repo.Sottoclasse(ctx, scelta.IDSottoclasse)
			if err != nil {
				return nil, err
			}
			if sotto == nil {
				return nil, errRichiesta("sottoclasse %q non trovata", scelta.IDSottoclasse)
			}
			if sotto.IDClasse != scelta.IDClasse {
				return nil, errRichiesta("la sottoclasse %q non appartiene alla classe %q", scelta.IDSottoclasse, scelta.IDClasse)
			}
			c.IDSottoclasse, c.NomeSottoclasse = scelta.IDSottoclasse, sotto.Nome
		}
		out = append(out, c)
	}
	return out, nil
}

func voceCatalogo(i IncantesimoCatalogo, origine string) IncantesimoDisponibile {
	classi := i.Classi
	if classi == nil {
		classi = []string{}
	}
	return IncantesimoDisponibile{
		ID: i.ID, Nome: i.Nome, Livello: i.Livello, ScuolaDiMagia: i.ScuolaDiMagia, Concentrazione: i.Concentrazione,
		Rituale: i.Rituale, Classi: classi, DocumentazioneRiferimento: i.Documentazione, Origine: origine,
	}
}

// voceContenuto traduce un contenuto di tipo incantesimo nella voce leggera.
func voceContenuto(c contenuti.Contenuto, origine string) (IncantesimoDisponibile, bool) {
	var inc incantesimi.Incantesimo
	if c.Tipo != TipoIncantesimo || json.Unmarshal(c.Dati, &inc) != nil {
		return IncantesimoDisponibile{}, false
	}
	classi := inc.Classi
	if classi == nil {
		classi = []string{}
	}
	mio := c.Mio
	return IncantesimoDisponibile{
		ID: c.ID, Nome: c.Nome, Livello: inc.Livello, ScuolaDiMagia: inc.ScuolaDiMagia, Concentrazione: inc.Concentrazione,
		Rituale: inc.Rituale, Classi: classi, DocumentazioneRiferimento: contenuti.DocumentazioneRiferimento,
		Origine: origine, Mio: &mio, Stato: c.Stato,
	}, true
}

// contenutiIncantesimo legge dall'archivio gli incantesimi degli utenti
// visibili a chi chiama, per gli ambiti chiesti.
func (s *service) contenutiIncantesimo(ctx context.Context, chi contenuti.Chiamante, quali []string) ([]contenuti.Contenuto, error) {
	var out []contenuti.Contenuto
	visti := map[string]bool{}
	for _, quale := range quali {
		var ambito string
		switch quale {
		case ContenutiPubblici:
			ambito = contenuti.AmbitoPubblici
		case ContenutiMiei:
			ambito = contenuti.AmbitoMiei
		default:
			return nil, errRichiesta("contenuti-utente: usare %q o %q", ContenutiPubblici, ContenutiMiei)
		}
		// tetto di sicurezza: 20 pagine da 100
		for pagina := 0; pagina < 20; pagina++ {
			elenco, err := s.archivio.Elenca(ctx, chi, contenuti.Filtri{Tipo: TipoIncantesimo, Ambito: ambito, Limit: 100, Offset: pagina * 100})
			if err != nil {
				return nil, err
			}
			for _, c := range elenco.Contenuti {
				if !visti[c.ID] {
					visti[c.ID] = true
					out = append(out, c)
				}
			}
			if len(elenco.Contenuti) < 100 {
				break
			}
		}
	}
	return out, nil
}

func (s *service) Disponibili(ctx context.Context, chi contenuti.Chiamante, req RichiestaDisponibili) (Disponibili, error) {
	classi, err := s.riconosci(contenuti.ConChiamante(ctx, chi), req.Classi)
	if err != nil {
		return Disponibili{}, err
	}
	if len(req.Includi) > MaxIncantesimi {
		return Disponibili{}, errRichiesta("includi: al massimo %d incantesimi", MaxIncantesimi)
	}
	out := Disponibili{Classi: classi, Incantesimi: []IncantesimoDisponibile{}, NonTrovati: []string{}}
	presenti := map[string]int{} // id → posizione in out.Incantesimi
	aggiungi := func(v IncantesimoDisponibile) {
		if _, ok := presenti[v.ID]; !ok {
			presenti[v.ID] = len(out.Incantesimi)
			out.Incantesimi = append(out.Incantesimi, v)
		}
	}
	// perID: per l'id che un incantesimo porta in `classi`, le classi della
	// richiesta che lo ammettono. Una classe di un utente vale anche per le
	// classi del catalogo di cui usa la lista (lista-incantesimi.come-classi),
	// sempre con la regola dei propri slot
	perID := map[string][]ClasseRiconosciuta{}
	var idClassi []string
	for _, c := range classi {
		perID[c.IDClasse] = append(perID[c.IDClasse], c)
		idClassi = append(idClassi, c.IDClasse)
		for _, come := range c.comeClassi {
			perID[come] = append(perID[come], c)
			idClassi = append(idClassi, come)
		}
	}
	ammesso := func(classiIncantesimo []string, livello int) bool {
		for _, id := range classiIncantesimo {
			for _, c := range perID[id] {
				if classeAmmette(c, livello, req.TuttiILivelli) {
					return true
				}
			}
		}
		return false
	}

	// 1. le liste delle classi, dal catalogo (un elenco di documenti vuoto,
	// diverso da assente, esclude il catalogo)
	senzaCatalogo := req.Documentazione != nil && len(req.Documentazione) == 0
	if len(idClassi) > 0 && !senzaCatalogo {
		catalogo, err := s.repo.IncantesimiDiClassi(ctx, idClassi, req.Documentazione)
		if err != nil {
			return Disponibili{}, err
		}
		for _, i := range catalogo {
			if ammesso(i.Classi, i.Livello) {
				aggiungi(voceCatalogo(i, OrigineClasse))
			}
		}
	}

	// 1b. gli incantesimi che le classi degli utenti aggiungono alla propria
	// lista, del catalogo o di utenti, con la regola degli slot della classe
	for _, c := range classi {
		var dalCatalogo []string
		for _, id := range c.aggiunti {
			if !èContenuto(id) {
				dalCatalogo = append(dalCatalogo, id)
				continue
			}
			contenuto, err := s.archivio.Leggi(ctx, chi, id)
			if errors.Is(err, contenuti.ErrNonTrovato) {
				continue
			}
			if err != nil {
				return Disponibili{}, err
			}
			if v, ok := voceContenuto(contenuto, OrigineClasse); ok && classeAmmette(c, v.Livello, req.TuttiILivelli) {
				aggiungi(v)
			}
		}
		if len(dalCatalogo) > 0 {
			voci, err := s.repo.IncantesimiPerID(ctx, dalCatalogo)
			if err != nil {
				return Disponibili{}, err
			}
			for _, i := range voci {
				if classeAmmette(c, i.Livello, req.TuttiILivelli) {
					aggiungi(voceCatalogo(i, OrigineClasse))
				}
			}
		}
	}

	// 2. gli incantesimi sempre preparati delle sottoclassi
	var diSottoclasse []string
	for _, c := range classi {
		if c.IDSottoclasse == "" {
			continue
		}
		if èContenuto(c.IDSottoclasse) {
			// la sottoclasse di un utente: i suoi incantesimi possono essere
			// del catalogo o di un utente a loro volta
			for _, id := range c.sempreDiSottoclasse {
				if !èContenuto(id) {
					diSottoclasse = append(diSottoclasse, id)
					continue
				}
				contenuto, err := s.archivio.Leggi(ctx, chi, id)
				if errors.Is(err, contenuti.ErrNonTrovato) {
					continue
				}
				if err != nil {
					return Disponibili{}, err
				}
				if v, ok := voceContenuto(contenuto, OrigineSottoclasse); ok {
					v.SemprePreparato = true
					aggiungi(v)
				}
			}
			continue
		}
		ids, err := s.repo.IncantesimiDiSottoclasse(ctx, c.IDSottoclasse, c.Livello)
		if err != nil {
			return Disponibili{}, err
		}
		diSottoclasse = append(diSottoclasse, ids...)
	}
	if len(diSottoclasse) > 0 {
		voci, err := s.repo.IncantesimiPerID(ctx, diSottoclasse)
		if err != nil {
			return Disponibili{}, err
		}
		for _, i := range voci {
			if pos, ok := presenti[i.ID]; ok {
				out.Incantesimi[pos].Origine, out.Incantesimi[pos].SemprePreparato = OrigineSottoclasse, true
				continue
			}
			v := voceCatalogo(i, OrigineSottoclasse)
			v.SemprePreparato = true
			aggiungi(v)
		}
	}

	// 3. gli incantesimi creati dagli utenti, con la stessa regola
	if len(req.ContenutiUtente) > 0 {
		contenutiUtente, err := s.contenutiIncantesimo(ctx, chi, req.ContenutiUtente)
		if err != nil {
			return Disponibili{}, err
		}
		for _, c := range contenutiUtente {
			if v, ok := voceContenuto(c, OrigineClasse); ok && ammesso(v.Classi, v.Livello) {
				aggiungi(v)
			}
		}
	}

	// 4. quelli chiesti comunque
	var dalCatalogo []string
	for _, id := range req.Includi {
		if _, ok := presenti[id]; ok {
			continue
		}
		if !èContenuto(id) {
			dalCatalogo = append(dalCatalogo, id)
			continue
		}
		c, err := s.archivio.Leggi(ctx, chi, id)
		if errors.Is(err, contenuti.ErrNonTrovato) {
			out.NonTrovati = append(out.NonTrovati, id)
			continue
		}
		if err != nil {
			return Disponibili{}, err
		}
		if v, ok := voceContenuto(c, OrigineIncluso); ok {
			aggiungi(v)
		} else {
			out.NonTrovati = append(out.NonTrovati, id)
		}
	}
	if len(dalCatalogo) > 0 {
		voci, err := s.repo.IncantesimiPerID(ctx, dalCatalogo)
		if err != nil {
			return Disponibili{}, err
		}
		for _, i := range voci {
			aggiungi(voceCatalogo(i, OrigineIncluso))
		}
		for _, id := range dalCatalogo {
			if _, ok := presenti[id]; !ok {
				out.NonTrovati = append(out.NonTrovati, id)
			}
		}
	}

	sort.SliceStable(out.Incantesimi, func(a, b int) bool {
		x, y := out.Incantesimi[a], out.Incantesimi[b]
		if x.Livello != y.Livello {
			return x.Livello < y.Livello
		}
		return strings.ToLower(x.Nome) < strings.ToLower(y.Nome)
	})
	return out, nil
}

// incantesimoCompleto legge un incantesimo, del catalogo o di un utente;
// restituisce nil se non esiste o chi chiama non può vederlo.
func (s *service) incantesimoCompleto(ctx context.Context, chi contenuti.Chiamante, id string) (*incantesimi.Incantesimo, error) {
	if !èContenuto(id) {
		inc, err := s.catalogo.GetByID(ctx, id)
		if errors.Is(err, incantesimi.ErrIncantesimoNotFound) {
			return nil, nil
		}
		return inc, err
	}
	c, err := s.archivio.Leggi(ctx, chi, id)
	if errors.Is(err, contenuti.ErrNonTrovato) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var inc incantesimi.Incantesimo
	if c.Tipo != TipoIncantesimo || json.Unmarshal(c.Dati, &inc) != nil {
		return nil, nil
	}
	inc.ID, inc.Nome, inc.DocumentazioneRiferimento = c.ID, c.Nome, contenuti.DocumentazioneRiferimento
	return &inc, nil
}

func (s *service) Carte(ctx context.Context, chi contenuti.Chiamante, req RichiestaCarte) (Carte, error) {
	if len(req.Incantesimi) == 0 {
		return Carte{}, errRichiesta("indicare almeno un incantesimo")
	}
	if len(req.Incantesimi) > MaxIncantesimi {
		return Carte{}, errRichiesta("al massimo %d incantesimi", MaxIncantesimi)
	}
	nomiClassi, err := s.repo.NomiClassi(ctx)
	if err != nil {
		return Carte{}, err
	}
	carte := make([]Carta, 0, len(req.Incantesimi))
	var mancanti []string
	for _, id := range req.Incantesimi {
		inc, err := s.incantesimoCompleto(ctx, chi, id)
		if err != nil {
			return Carte{}, err
		}
		if inc == nil {
			mancanti = append(mancanti, id)
			continue
		}
		carte = append(carte, CartaDa(*inc, nomiClassi))
	}
	if len(mancanti) > 0 {
		return Carte{}, errRichiesta("incantesimi non trovati: %s", strings.Join(mancanti, ", "))
	}
	documento, esiti, err := GeneraCarte(carte)
	if err != nil {
		return Carte{}, err
	}
	out := Carte{PDF: documento}
	for _, e := range esiti {
		if e.Modo == TestoAbbreviato {
			out.Abbreviate = append(out.Abbreviate, e.ID)
		}
	}
	return out, nil
}
