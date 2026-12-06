package incontri

import (
	"context"
	"encoding/json"
	"errors"
)

type service struct {
	repo Repository
	// utenti: i mostri creati dagli utenti; nil se non collegati
	utenti MostriUtente
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) BudgetPE(ctx context.Context) (RispostaBudget, error) {
	righe, err := s.repo.BudgetPE(ctx)
	if err != nil {
		return RispostaBudget{}, err
	}
	if righe == nil {
		righe = []BudgetLivello{}
	}
	return RispostaBudget{BudgetPE: righe}, nil
}

// ElencoMostri restituisce l'elenco leggero dei mostri per comporre un incontro.
func (s *service) ElencoMostri(ctx context.Context, f FiltriMostri) (RispostaElencoMostri, error) {
	if f.Limit <= 0 {
		f.Limit = 20
	}
	if f.Limit > 100 {
		f.Limit = 100
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	if f.PEMassimo != nil && *f.PEMassimo < 0 {
		return RispostaElencoMostri{}, errRichiesta("pe-massimo non può essere negativo")
	}
	var utenti []MostroElenco
	switch f.Fonte {
	case "", FonteCatalogo:
	case FonteUtenti, FonteTutti:
		if s.utenti != nil {
			var err error
			if utenti, err = s.utenti.Elenco(ctx); err != nil {
				return RispostaElencoMostri{}, err
			}
		}
		if f.Fonte == FonteUtenti {
			pagina, totale := filtraMostriUtente(utenti, f)
			return RispostaElencoMostri{NumeroDiElementi: totale, Mostri: pagina}, nil
		}
		return s.elencoUnito(ctx, f, utenti)
	default:
		return RispostaElencoMostri{}, errRichiesta("fonte non valida: usare %q, %q o %q", FonteCatalogo, FonteUtenti, FonteTutti)
	}
	mostri, totale, err := s.repo.ElencoMostri(ctx, f)
	if err != nil {
		return RispostaElencoMostri{}, err
	}
	if mostri == nil {
		mostri = []MostroElenco{}
	}
	return RispostaElencoMostri{NumeroDiElementi: totale, Mostri: mostri}, nil
}

// elencoUnito mette in un solo elenco il catalogo e i mostri degli utenti, con
// lo stesso ordine e la paginazione sull'elenco unito. Del catalogo basta
// leggere le prime offset+limit voci: quelle successive non possono entrare
// nella pagina.
func (s *service) elencoUnito(ctx context.Context, f FiltriMostri, utenti []MostroElenco) (RispostaElencoMostri, error) {
	fc := f
	fc.Offset, fc.Limit = 0, f.Offset+f.Limit
	catalogo, totaleCatalogo, err := s.repo.ElencoMostri(ctx, fc)
	if err != nil {
		return RispostaElencoMostri{}, err
	}
	propri := filtraMostri(utenti, f)
	unito := append(append([]MostroElenco{}, catalogo...), propri...)
	ordinaMostri(unito)
	return RispostaElencoMostri{NumeroDiElementi: totaleCatalogo + len(propri), Mostri: paginaMostri(unito, f)}, nil
}

// Calcola il budget di PE del gruppo e, se la richiesta ha dei mostri, i PE
// spesi e la difficoltà risultante.
//
// L'SRD dà il budget per personaggio in base al livello del gruppo e lo
// moltiplica per il numero di personaggi. Con livelli diversi tra i membri si
// somma il budget di ogni personaggio al proprio livello: con livelli tutti
// uguali il risultato coincide con quello dell'SRD.
func (s *service) Calcola(ctx context.Context, req RichiestaCalcolo) (RispostaCalcolo, error) {
	if len(req.Livelli) == 0 {
		return RispostaCalcolo{}, errRichiesta("il campo 'livelli' è obbligatorio: un livello per ogni personaggio del gruppo")
	}
	if len(req.Livelli) > MaxPersonaggi {
		return RispostaCalcolo{}, errRichiesta("troppi personaggi: massimo %d", MaxPersonaggi)
	}
	for _, l := range req.Livelli {
		if l < LivelloMinimo || l > LivelloMassimo {
			return RispostaCalcolo{}, errRichiesta("livello %d non valido: deve essere tra %d e %d", l, LivelloMinimo, LivelloMassimo)
		}
	}
	if len(req.Mostri) > MaxMostri {
		return RispostaCalcolo{}, errRichiesta("troppi mostri diversi: massimo %d", MaxMostri)
	}
	for _, m := range req.Mostri {
		if m.IDMostro == "" {
			return RispostaCalcolo{}, errRichiesta("ogni mostro deve avere 'id-mostro'")
		}
		if m.Quantita < 1 || m.Quantita > MaxQuantita {
			return RispostaCalcolo{}, errRichiesta("quantità %d non valida per %q: deve essere tra 1 e %d", m.Quantita, m.IDMostro, MaxQuantita)
		}
	}

	tabella, err := s.repo.BudgetPE(ctx)
	if err != nil {
		return RispostaCalcolo{}, err
	}
	perLivello := make(map[int]BudgetLivello, len(tabella))
	for _, r := range tabella {
		perLivello[r.Livello] = r
	}

	out := RispostaCalcolo{
		NumeroPersonaggi: len(req.Livelli),
		Livelli:          req.Livelli,
		Mostri:           []MostroCalcolato{},
	}
	for _, l := range req.Livelli {
		r, ok := perLivello[l]
		if !ok {
			return RispostaCalcolo{}, ErrBudgetNonDisponibile
		}
		out.Budget.Facile += r.Facile
		out.Budget.Media += r.Media
		out.Budget.Difficile += r.Difficile
	}

	if len(req.Mostri) > 0 {
		// dal catalogo in una sola lettura; i mostri degli utenti dall'archivio
		var ids []string
		for _, m := range req.Mostri {
			if !èContenuto(m.IDMostro) {
				ids = append(ids, m.IDMostro)
			}
		}
		dati := map[string]MostroPE{}
		if len(ids) > 0 {
			var err error
			if dati, err = s.repo.PEMostri(ctx, ids); err != nil {
				return RispostaCalcolo{}, err
			}
		}
		for _, m := range req.Mostri {
			if _, letto := dati[m.IDMostro]; letto || !èContenuto(m.IDMostro) || s.utenti == nil {
				continue
			}
			dUtente, err := s.utenti.PEMostro(ctx, m.IDMostro)
			if err != nil {
				return RispostaCalcolo{}, err
			}
			if dUtente != nil {
				dati[m.IDMostro] = *dUtente
			}
		}
		for _, m := range req.Mostri {
			d, ok := dati[m.IDMostro]
			if !ok && req.OmettiNonTrovati {
				out.MostriNonTrovati = append(out.MostriNonTrovati, m.IDMostro)
				continue
			}
			if !ok {
				return RispostaCalcolo{}, &ErrMostroNonTrovato{ID: m.IDMostro}
			}
			if d.PE == nil {
				return RispostaCalcolo{}, errRichiesta("%s non ha punti esperienza: non può essere messo a budget", d.Nome)
			}
			pe := *d.PE
			if m.NellaTana && d.PETana != nil {
				pe = *d.PETana
			}
			out.Mostri = append(out.Mostri, MostroCalcolato{
				IDMostro: d.ID, Nome: d.Nome, GradoSfida: d.GradoSfida,
				Quantita: m.Quantita, NellaTana: m.NellaTana && d.PETana != nil,
				PE: pe, PETotali: pe * m.Quantita,
			})
			out.PETotali += pe * m.Quantita
		}
		if len(out.Mostri) > 0 {
			difficolta := difficoltaPer(out.PETotali, out.Budget)
			out.Difficolta = &difficolta
		}
	}

	out.Residuo = Budget{
		Facile:    out.Budget.Facile - out.PETotali,
		Media:     out.Budget.Media - out.PETotali,
		Difficile: out.Budget.Difficile - out.PETotali,
	}
	return out, nil
}

// ValidaIncontroSalvato controlla un incontro salvato dagli utenti (schema
// IncontroSalvato) con le stesse regole del calcolo: livelli validi, mostri
// esistenti e con punti esperienza. Restituisce il messaggio per l'utente
// se l'incontro non è valido, "" se lo è.
func ValidaIncontroSalvato(svc Service) func(ctx context.Context, dati json.RawMessage) (string, error) {
	return func(ctx context.Context, dati json.RawMessage) (string, error) {
		var req RichiestaCalcolo
		if err := json.Unmarshal(dati, &req); err != nil {
			return "incontro non leggibile", nil
		}
		_, err := svc.Calcola(ctx, req)
		var errReq *ErrRichiesta
		var errMostro *ErrMostroNonTrovato
		if errors.As(err, &errReq) || errors.As(err, &errMostro) {
			return err.Error(), nil
		}
		return "", err
	}
}

// difficoltaPer restituisce la difficoltà più bassa il cui budget copre i
// PE spesi ("spendi quanto più possibile i PE nel budget senza sforare").
func difficoltaPer(pe int, b Budget) string {
	switch {
	case pe <= b.Facile:
		return DifficoltaFacile
	case pe <= b.Media:
		return DifficoltaMedia
	case pe <= b.Difficile:
		return DifficoltaDifficile
	}
	return DifficoltaMortale
}
