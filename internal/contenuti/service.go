package contenuti

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"
	"unicode/utf8"
)

type service struct {
	repo       Repository
	validatore Validatore
	adesso     func() time.Time
}

func NewService(repo Repository, validatore Validatore) Service {
	return &service{repo: repo, validatore: validatore, adesso: func() time.Time { return time.Now().UTC() }}
}

func nuovoID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "cu-" + hex.EncodeToString(b), nil
}

func nomeValido(nome string) (string, error) {
	nome = strings.TrimSpace(nome)
	if nome == "" {
		return "", errRichiesta("il campo 'nome' è obbligatorio")
	}
	if utf8.RuneCountInString(nome) > MaxNome {
		return "", errRichiesta("il nome può avere al massimo %d caratteri", MaxNome)
	}
	return nome, nil
}

func (c Contenuto) di(chi Chiamante) bool {
	return c.OwnerType == chi.OwnerType && c.OwnerID == chi.OwnerID
}

// vista prepara il contenuto per chi chiama: segna se è suo e nasconde la
// nota di revisione a chi non è né il proprietario né un amministratore.
func vista(c Contenuto, chi Chiamante) Contenuto {
	c.Mio = c.di(chi)
	c.DocumentazioneRiferimento = DocumentazioneRiferimento
	if !c.Mio && !chi.Admin {
		c.NotaRevisione = nil
	}
	return c
}

func (s *service) Crea(ctx context.Context, chi Chiamante, req NuovoContenuto) (Contenuto, error) {
	nome, err := nomeValido(req.Nome)
	if err != nil {
		return Contenuto{}, err
	}
	if len(req.Dati) == 0 {
		return Contenuto{}, errRichiesta("il campo 'dati' è obbligatorio")
	}
	if err := s.validatore.Valida(ConChiamante(ctx, chi), req.Tipo, req.Dati); err != nil {
		return Contenuto{}, err
	}
	quanti, err := s.repo.ContaDi(ctx, chi.OwnerType, chi.OwnerID)
	if err != nil {
		return Contenuto{}, err
	}
	if quanti >= MaxContenutiPerProprietario {
		return Contenuto{}, errRichiesta("raggiunto il numero massimo di contenuti (%d): cancellane qualcuno", MaxContenutiPerProprietario)
	}
	id, err := nuovoID()
	if err != nil {
		return Contenuto{}, err
	}
	dati, err := s.validatore.Normalizza(ConChiamante(ctx, chi), req.Tipo, id, req.Dati)
	if err != nil {
		return Contenuto{}, err
	}
	ora := s.adesso()
	c := Contenuto{
		ID: id, Tipo: req.Tipo, Nome: nome, Stato: StatoPrivato, Dati: dati,
		CreatoIl: ora, AggiornatoIl: ora, OwnerType: chi.OwnerType, OwnerID: chi.OwnerID,
	}
	if err := s.repo.Inserisci(ctx, c); err != nil {
		return Contenuto{}, err
	}
	return vista(c, chi), nil
}

// trovaVisibile restituisce il contenuto se chi chiama può vederlo: è suo, è
// pubblico, oppure chi chiama è un amministratore.
func (s *service) trovaVisibile(ctx context.Context, chi Chiamante, id string) (*Contenuto, error) {
	c, err := s.repo.Trova(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil || !(c.di(chi) || c.Stato == StatoPubblico || chi.Admin) {
		return nil, ErrNonTrovato
	}
	return c, nil
}

func (s *service) Leggi(ctx context.Context, chi Chiamante, id string) (Contenuto, error) {
	c, err := s.trovaVisibile(ctx, chi, id)
	if err != nil {
		return Contenuto{}, err
	}
	return vista(*c, chi), nil
}

func (s *service) Elenca(ctx context.Context, chi Chiamante, f Filtri) (Elenco, error) {
	switch f.Ambito {
	case "":
		f.Ambito = AmbitoTutti
	case AmbitoMiei, AmbitoPubblici, AmbitoTutti:
	case AmbitoInAttesa:
		if !chi.Admin {
			return Elenco{}, ErrVietato
		}
	default:
		return Elenco{}, errRichiesta("ambito non valido: usare miei, pubblici, tutti o in-attesa")
	}
	if f.Limit <= 0 {
		f.Limit = 20
	}
	if f.Limit > 100 {
		f.Limit = 100
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	f.Nome = strings.TrimSpace(f.Nome)
	if f.Ruolo != "" && f.Ruolo != "giocatore" && f.Ruolo != "png" {
		return Elenco{}, errRichiesta("ruolo non valido: usare giocatore o png")
	}
	voci, totale, err := s.repo.Elenca(ctx, chi, f)
	if err != nil {
		return Elenco{}, err
	}
	out := Elenco{NumeroDiElementi: totale, Contenuti: make([]Contenuto, 0, len(voci))}
	for _, c := range voci {
		out.Contenuti = append(out.Contenuti, vista(c, chi))
	}
	return out, nil
}

func (s *service) Modifica(ctx context.Context, chi Chiamante, id string, req ModificaContenuto) (Contenuto, error) {
	c, err := s.trovaVisibile(ctx, chi, id)
	if err != nil {
		return Contenuto{}, err
	}
	// solo il proprietario modifica: un amministratore approva, rifiuta o
	// cancella, ma non riscrive i contenuti degli altri
	if !c.di(chi) {
		return Contenuto{}, ErrVietato
	}
	if req.Nome == nil && len(req.Dati) == 0 {
		return Contenuto{}, errRichiesta("indicare almeno uno tra 'nome' e 'dati'")
	}
	if req.Nome != nil {
		nome, err := nomeValido(*req.Nome)
		if err != nil {
			return Contenuto{}, err
		}
		c.Nome = nome
	}
	if len(req.Dati) > 0 {
		if err := s.validatore.Valida(ConChiamante(ctx, chi), c.Tipo, req.Dati); err != nil {
			return Contenuto{}, err
		}
		dati, err := s.validatore.Normalizza(ConChiamante(ctx, chi), c.Tipo, c.ID, req.Dati)
		if err != nil {
			return Contenuto{}, err
		}
		c.Dati = dati
	}
	// ciò che è pubblico (o in attesa di esserlo) è ciò che è stato visto da
	// un amministratore: una modifica riporta il contenuto a privato
	if c.Stato != StatoPrivato {
		c.Stato = StatoPrivato
		c.RichiestoIl, c.DecisoIl = nil, nil
	}
	c.AggiornatoIl = s.adesso()
	if err := s.repo.Aggiorna(ctx, *c, ""); err != nil {
		return Contenuto{}, err
	}
	return vista(*c, chi), nil
}

func (s *service) Elimina(ctx context.Context, chi Chiamante, id string) error {
	c, err := s.trovaVisibile(ctx, chi, id)
	if err != nil {
		return err
	}
	if !c.di(chi) && !chi.Admin {
		return ErrVietato
	}
	return s.repo.Elimina(ctx, id)
}

func (s *service) RichiediPubblicazione(ctx context.Context, chi Chiamante, id string) (Contenuto, error) {
	c, err := s.trovaVisibile(ctx, chi, id)
	if err != nil {
		return Contenuto{}, err
	}
	if !c.di(chi) {
		return Contenuto{}, ErrVietato
	}
	switch c.Stato {
	case StatoInAttesa:
		return Contenuto{}, &ErrStato{"la pubblicazione è già stata richiesta"}
	case StatoPubblico:
		return Contenuto{}, &ErrStato{"il contenuto è già pubblico"}
	}
	ora := s.adesso()
	c.Stato, c.RichiestoIl, c.DecisoIl, c.NotaRevisione = StatoInAttesa, &ora, nil, nil
	c.AggiornatoIl = ora
	if err := s.repo.Aggiorna(ctx, *c, ""); err != nil {
		return Contenuto{}, err
	}
	return vista(*c, chi), nil
}

func (s *service) Decidi(ctx context.Context, chi Chiamante, id string, d Decisione) (Contenuto, error) {
	if !chi.Admin {
		return Contenuto{}, ErrVietato
	}
	if d.Esito != EsitoApprovato && d.Esito != EsitoRifiutato {
		return Contenuto{}, errRichiesta("esito non valido: usare approvato o rifiutato")
	}
	nota := strings.TrimSpace(d.Nota)
	if utf8.RuneCountInString(nota) > MaxNota {
		return Contenuto{}, errRichiesta("la nota può avere al massimo %d caratteri", MaxNota)
	}
	c, err := s.repo.Trova(ctx, id)
	if err != nil {
		return Contenuto{}, err
	}
	if c == nil {
		return Contenuto{}, ErrNonTrovato
	}
	if c.Stato != StatoInAttesa {
		return Contenuto{}, &ErrStato{"il contenuto non è in attesa di pubblicazione"}
	}
	ora := s.adesso()
	c.Stato = StatoPubblico
	if d.Esito == EsitoRifiutato {
		c.Stato = StatoRifiutato
	}
	c.DecisoIl, c.AggiornatoIl = &ora, ora
	c.NotaRevisione = nil
	if nota != "" {
		c.NotaRevisione = &nota
	}
	if err := s.repo.Aggiorna(ctx, *c, chi.OwnerType+":"+chi.OwnerID); err != nil {
		return Contenuto{}, err
	}
	return vista(*c, chi), nil
}
