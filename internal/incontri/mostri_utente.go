package incontri

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strings"

	"quintaedizione.api/internal/contenuti"
)

// Mostri creati dagli utenti (contenuti di tipo "mostro" dell'archivio): si
// mettono a budget come quelli del catalogo. Chi chiama vede i propri e
// quelli pubblici: l'identità arriva dal contesto (contenuti.ConChiamante).

// TipoContenutoMostro è il tipo di contenuto dei mostri degli utenti.
const TipoContenutoMostro = "mostro"

// Fonti dell'elenco dei mostri (FiltriMostri.Fonte).
const (
	FonteCatalogo = "catalogo"
	FonteUtenti   = "utenti"
	// FonteTutti: catalogo e mostri degli utenti in un solo elenco
	FonteTutti = "tutti"
)

// MostriUtente dà al calcolo i mostri degli utenti visibili a chi chiama.
type MostriUtente interface {
	// PEMostro restituisce nil se il mostro non esiste o non è visibile.
	PEMostro(ctx context.Context, id string) (*MostroPE, error)
	Elenco(ctx context.Context) ([]MostroElenco, error)
}

// ArchivioContenuti è la parte dell'archivio dei contenuti che serve qui.
type ArchivioContenuti interface {
	Leggi(ctx context.Context, chi contenuti.Chiamante, id string) (contenuti.Contenuto, error)
	Elenca(ctx context.Context, chi contenuti.Chiamante, f contenuti.Filtri) (contenuti.Elenco, error)
}

// CollegaMostriUtente fa usare al servizio i mostri degli utenti. Si collega
// dopo la costruzione perché l'archivio, a sua volta, valida gli incontri
// salvati con questo servizio.
func CollegaMostriUtente(svc Service, fonte MostriUtente) {
	if s, ok := svc.(*service); ok {
		s.utenti = fonte
	}
}

// èContenuto dice se un id è quello di un contenuto dell'archivio.
func èContenuto(id string) bool { return strings.HasPrefix(id, "cu-") }

type mostriDaArchivio struct {
	archivio ArchivioContenuti
}

func NuoviMostriUtente(archivio ArchivioContenuti) MostriUtente {
	return &mostriDaArchivio{archivio: archivio}
}

// datiMostro è ciò che del documento di un mostro serve agli incontri.
type datiMostro struct {
	Taglia          string   `json:"taglia"`
	TipoCreatura    string   `json:"tipo-creatura"`
	GradoSfida      *float64 `json:"grado-sfida"`
	PuntiEsperienza []struct {
		Valore     int     `json:"valore"`
		Situazione *string `json:"situazione"`
	} `json:"punti-esperienza"`
	Habitat []struct {
		ID string `json:"id-habitat"`
	} `json:"habitat"`
}

func leggiMostro(c contenuti.Contenuto) (MostroElenco, bool) {
	var d datiMostro
	if c.Tipo != TipoContenutoMostro || json.Unmarshal(c.Dati, &d) != nil {
		return MostroElenco{}, false
	}
	m := MostroElenco{ID: c.ID, Nome: c.Nome, Taglia: d.Taglia, TipoCreatura: d.TipoCreatura, GradoSfida: d.GradoSfida}
	for _, h := range d.Habitat {
		m.habitat = append(m.habitat, h.ID)
	}
	for _, pe := range d.PuntiEsperienza {
		valore := pe.Valore
		if pe.Situazione == nil || *pe.Situazione == "" {
			m.PE = &valore
		} else if *pe.Situazione == "nella tana" {
			m.PENellaTana = &valore
		}
	}
	return m, true
}

func (f *mostriDaArchivio) PEMostro(ctx context.Context, id string) (*MostroPE, error) {
	chi, ok := contenuti.ChiamanteDa(ctx)
	if !ok {
		return nil, nil
	}
	c, err := f.archivio.Leggi(ctx, chi, id)
	if errors.Is(err, contenuti.ErrNonTrovato) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	m, ok := leggiMostro(c)
	if !ok {
		return nil, nil
	}
	out := &MostroPE{ID: m.ID, Nome: m.Nome, PE: m.PE, PETana: m.PENellaTana}
	if m.GradoSfida != nil {
		out.GradoSfida = *m.GradoSfida
	}
	return out, nil
}

func (f *mostriDaArchivio) Elenco(ctx context.Context) ([]MostroElenco, error) {
	chi, ok := contenuti.ChiamanteDa(ctx)
	if !ok {
		return nil, nil
	}
	var out []MostroElenco
	visti := map[string]bool{}
	for _, ambito := range []string{contenuti.AmbitoMiei, contenuti.AmbitoPubblici} {
		// tetto di sicurezza: 20 pagine da 100
		for pagina := 0; pagina < 20; pagina++ {
			elenco, err := f.archivio.Elenca(ctx, chi, contenuti.Filtri{Tipo: TipoContenutoMostro, Ambito: ambito, Limit: 100, Offset: pagina * 100})
			if err != nil {
				return nil, err
			}
			for _, c := range elenco.Contenuti {
				if m, ok := leggiMostro(c); ok && !visti[c.ID] {
					visti[c.ID] = true
					out = append(out, m)
				}
			}
			if len(elenco.Contenuti) < 100 {
				break
			}
		}
	}
	return out, nil
}

// filtraMostriUtente applica all'elenco dei mostri degli utenti gli stessi
// filtri e lo stesso ordine dell'elenco del catalogo (PE decrescenti, poi
// nome), e ne restituisce la pagina chiesta con il totale.
func filtraMostriUtente(mostri []MostroElenco, f FiltriMostri) ([]MostroElenco, int) {
	tenuti := filtraMostri(mostri, f)
	ordinaMostri(tenuti)
	return paginaMostri(tenuti, f), len(tenuti)
}

// filtraMostri tiene i mostri che rispettano i filtri.
func filtraMostri(mostri []MostroElenco, f FiltriMostri) []MostroElenco {
	nome := strings.ToLower(f.Nome)
	var tenuti []MostroElenco
	for _, m := range mostri {
		switch {
		case nome != "" && !strings.Contains(strings.ToLower(m.Nome), nome):
		case f.TipoCreatura != "" && m.TipoCreatura != f.TipoCreatura:
		case f.Habitat != "" && !slices.Contains(m.habitat, f.Habitat):
		case f.Taglia != "" && m.Taglia != f.Taglia:
		case f.GradoSfida != nil && (m.GradoSfida == nil || *m.GradoSfida != *f.GradoSfida):
		case f.PEMassimo != nil && (m.PE == nil || *m.PE > *f.PEMassimo):
		default:
			tenuti = append(tenuti, m)
		}
	}
	return tenuti
}

// ordinaMostri ordina come l'elenco del catalogo: PE decrescenti, poi nome; i
// mostri senza PE in fondo.
func ordinaMostri(tenuti []MostroElenco) {
	pe := func(m MostroElenco) int {
		if m.PE == nil {
			return -1
		}
		return *m.PE
	}
	sort.SliceStable(tenuti, func(a, b int) bool {
		if pe(tenuti[a]) != pe(tenuti[b]) {
			return pe(tenuti[a]) > pe(tenuti[b])
		}
		return strings.ToLower(tenuti[a].Nome) < strings.ToLower(tenuti[b].Nome)
	})
}

// paginaMostri restituisce la pagina chiesta di un elenco già ordinato.
func paginaMostri(tenuti []MostroElenco, f FiltriMostri) []MostroElenco {
	if f.Offset >= len(tenuti) {
		return []MostroElenco{}
	}
	fine := f.Offset + f.Limit
	if fine > len(tenuti) {
		fine = len(tenuti)
	}
	return tenuti[f.Offset:fine]
}
