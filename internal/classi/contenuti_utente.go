package classi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"quintaedizione.api/internal/common"
)

// Sottoclassi e classi create dagli utenti: i due tipi di contenuto
// dell'archivio, con i controlli che gli schemi dello swagger non possono
// esprimere e gli identificativi interni che nel catalogo genera la pipeline.

const (
	// TipoContenutoSottoclasse: contenuti con lo schema DatiSottoClasse
	TipoContenutoSottoclasse = "sottoclasse"
	// TipoContenutoClasse: contenuti con lo schema DatiClasse
	TipoContenutoClasse = "classe"
	// tipoContenutoIncantesimo: gli incantesimi degli utenti (internal/deck)
	tipoContenutoIncantesimo = "incantesimo"

	prefissoContenuto = "cu-"
	// sorgenteClasse, sorgenteSottoclasse: i valori di Tratto.tipo-di-sorgente
	// per i privilegi di una classe e di una sottoclasse
	sorgenteClasse      = "Classe"
	sorgenteSottoclasse = "Sottoclasse"
	livelloMassimo      = 20
)

// Riferimenti dice se ciò a cui una sottoclasse o una classe rimanda esiste.
type Riferimenti struct {
	// ClasseCatalogo: l'id è di una classe del catalogo
	ClasseCatalogo func(ctx context.Context, id string) (bool, error)
	// IncantesimiCatalogo: quali di quegli id sono incantesimi del catalogo
	IncantesimiCatalogo func(ctx context.Context, ids []string) (map[string]bool, error)
	// ContenutoVisibile: l'id è di un contenuto di quel tipo che chi chiama
	// può vedere (suo, oppure pubblico)
	ContenutoVisibile func(ctx context.Context, id, tipo string) (bool, error)
}

func riservate(chiavi map[string]json.RawMessage) string {
	for _, riservata := range []string{"id", "documentazione-di-riferimento"} {
		if _, ok := chiavi[riservata]; ok {
			return fmt.Sprintf("la proprietà %q è assegnata dall'archivio e non va indicata", riservata)
		}
	}
	return ""
}

// validaLivelli controlla i blocchi per livello: livelli tra 1 e 20 non
// ripetuti, privilegi con un nome.
func validaLivelli(proprieta string, livelli []ProprietaLivello) string {
	visti := map[int]bool{}
	for _, l := range livelli {
		if l.LivelloClasse < 1 || l.LivelloClasse > livelloMassimo {
			return fmt.Sprintf("%s: il livello di classe deve essere tra 1 e %d", proprieta, livelloMassimo)
		}
		if visti[l.LivelloClasse] {
			return fmt.Sprintf("%s: il livello %d compare più di una volta", proprieta, l.LivelloClasse)
		}
		visti[l.LivelloClasse] = true
		for _, t := range l.TrattoDiClasse {
			if strings.TrimSpace(t.Nome) == "" {
				return fmt.Sprintf("%s: al livello %d c'è un privilegio senza nome", proprieta, l.LivelloClasse)
			}
		}
		// un valore della tabella è un intero oppure un dado, non tutti e due
		for _, v := range l.ValoriDiClasse {
			if strings.TrimSpace(v.Nome) == "" {
				return fmt.Sprintf("%s: al livello %d c'è un valore della tabella senza nome", proprieta, l.LivelloClasse)
			}
			dado := v.TipoDado != nil || v.NumeroDadi != nil
			if (v.Valore != nil) == dado || (dado && v.TipoDado == nil) {
				return fmt.Sprintf("%s: al livello %d il valore %q deve avere un intero (valore) oppure un dado (numero-dadi e tipo-dado)", proprieta, l.LivelloClasse, v.Nome)
			}
		}
	}
	return validaColonne(proprieta, livelli)
}

// validaColonne: ogni colonna della tabella (risorse-di-classe,
// valori-di-classe) indica il privilegio a cui appartiene, e il privilegio è
// uno di quelli che il contenuto stesso dà, a qualsiasi livello (richiesta
// dell'utente del 6/12/2026).
func validaColonne(proprieta string, livelli []ProprietaLivello) string {
	privilegi := map[string]bool{}
	for _, l := range livelli {
		for _, t := range l.TrattoDiClasse {
			privilegi[strings.ToLower(strings.TrimSpace(t.Nome))] = true
		}
	}
	controlla := func(livello int, colonna string, privilegio *string) string {
		if privilegio == nil || strings.TrimSpace(*privilegio) == "" {
			return fmt.Sprintf("%s: al livello %d la colonna %q deve indicare il privilegio a cui appartiene", proprieta, livello, colonna)
		}
		if !privilegi[strings.ToLower(strings.TrimSpace(*privilegio))] {
			return fmt.Sprintf("%s: al livello %d la colonna %q indica il privilegio %q, che non c'è tra i privilegi", proprieta, livello, colonna, *privilegio)
		}
		return ""
	}
	for _, l := range livelli {
		for _, r := range l.RisorseDiClasse {
			if m := controlla(l.LivelloClasse, r.Nome, r.Privilegio); m != "" {
				return m
			}
		}
		for _, v := range l.ValoriDiClasse {
			if m := controlla(l.LivelloClasse, v.Nome, v.Privilegio); m != "" {
				return m
			}
		}
	}
	return ""
}

// ValidaSottoclasseUtente controlla una sottoclasse creata da un utente
// (schema DatiSottoClasse dello swagger), per ciò che lo schema non può
// esprimere: lo schema è condiviso con il catalogo e lascia passare proprietà
// in più, che qui non sono ammesse; identificativo e documento di riferimento
// li assegna l'archivio; la classe a cui appartiene deve esistere, nel
// catalogo o tra le classi che chi salva può vedere; lo stesso gli
// incantesimi sempre preparati; ogni livello compare una volta sola.
// Restituisce il messaggio per l'utente, "" se la sottoclasse va bene.
func ValidaSottoclasseUtente(rif Riferimenti) func(ctx context.Context, dati json.RawMessage) (string, error) {
	return func(ctx context.Context, dati json.RawMessage) (string, error) {
		var chiavi map[string]json.RawMessage
		if err := json.Unmarshal(dati, &chiavi); err != nil {
			return "sottoclasse non leggibile", nil
		}
		if messaggio := riservate(chiavi); messaggio != "" {
			return messaggio, nil
		}
		var s SottoClasse
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&s); err != nil {
			return "sottoclasse non valida: " + strings.TrimPrefix(err.Error(), "json: "), nil
		}
		if strings.TrimSpace(s.Nome) == "" {
			return "il nome è obbligatorio", nil
		}

		idClasse := strings.TrimSpace(s.IDClasseAssociata)
		if idClasse == "" {
			return "la classe a cui la sottoclasse appartiene è obbligatoria", nil
		}
		var esiste bool
		var err error
		if strings.HasPrefix(idClasse, prefissoContenuto) {
			esiste, err = rif.ContenutoVisibile(ctx, idClasse, TipoContenutoClasse)
		} else {
			esiste, err = rif.ClasseCatalogo(ctx, idClasse)
		}
		if err != nil {
			return "", err
		}
		if !esiste {
			return fmt.Sprintf("classe %q non trovata", idClasse), nil
		}

		if messaggio := validaLivelli("proprietà-di-sottoclasse", s.ProprietaDiSottoclasse); messaggio != "" {
			return messaggio, nil
		}
		if messaggio := validaOpzioni("opzioni-di-sottoclasse", s.OpzioniDiSottoclasse); messaggio != "" {
			return messaggio, nil
		}
		var dalCatalogo []string
		for _, l := range s.ProprietaDiSottoclasse {
			for _, i := range l.IncantesimiDiSottoclasse {
				if !strings.HasPrefix(i.IDIncantesimo, prefissoContenuto) {
					dalCatalogo = append(dalCatalogo, i.IDIncantesimo)
					continue
				}
				visibile, err := rif.ContenutoVisibile(ctx, i.IDIncantesimo, tipoContenutoIncantesimo)
				if err != nil {
					return "", err
				}
				if !visibile {
					return fmt.Sprintf("incantesimo %q non trovato", i.IDIncantesimo), nil
				}
			}
		}
		if len(dalCatalogo) > 0 {
			trovati, err := rif.IncantesimiCatalogo(ctx, dalCatalogo)
			if err != nil {
				return "", err
			}
			for _, id := range dalCatalogo {
				if !trovati[id] {
					return fmt.Sprintf("incantesimo %q non trovato", id), nil
				}
			}
		}
		return "", nil
	}
}

// ValidaClasseUtente controlla una classe creata da un utente (schema
// DatiClasse dello swagger), per ciò che lo schema non può esprimere: lo
// schema è condiviso con il catalogo e lascia passare proprietà in più, che
// qui non sono ammesse; identificativo e documento di riferimento li assegna
// l'archivio, e l'elenco delle sottoclassi si ricava dalle sottoclassi che
// indicano la classe; ogni livello compare una volta sola. Restituisce il
// messaggio per l'utente, "" se la classe va bene.
func ValidaClasseUtente(rif Riferimenti) func(ctx context.Context, dati json.RawMessage) (string, error) {
	return func(ctx context.Context, dati json.RawMessage) (string, error) {
		var chiavi map[string]json.RawMessage
		if err := json.Unmarshal(dati, &chiavi); err != nil {
			return "classe non leggibile", nil
		}
		if messaggio := riservate(chiavi); messaggio != "" {
			return messaggio, nil
		}
		if _, ok := chiavi["elenco-sottoclassi"]; ok {
			return `la proprietà "elenco-sottoclassi" non va indicata: le sottoclassi di una classe sono quelle che la indicano in id-classe-associata`, nil
		}
		var c Classe
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&c); err != nil {
			return "classe non valida: " + strings.TrimPrefix(err.Error(), "json: "), nil
		}
		if strings.TrimSpace(c.Nome) == "" {
			return "il nome è obbligatorio", nil
		}
		// il blocco per livello è lo stesso delle sottoclassi in Go, non nello
		// schema: gli incantesimi sempre preparati sono solo delle sottoclassi
		for _, l := range c.ProprietaDiClasse {
			if l.IncantesimiDiSottoclasse != nil {
				return `classe non valida: "incantesimi-di-sottoclasse" è una proprietà dei livelli delle sottoclassi`, nil
			}
		}
		if messaggio := validaLivelli("proprietà-di-classe", c.ProprietaDiClasse); messaggio != "" {
			return messaggio, nil
		}
		if messaggio := validaOpzioni("opzioni-di-classe", c.OpzioniDiClasse); messaggio != "" {
			return messaggio, nil
		}
		// la lista degli incantesimi: classi del catalogo e incantesimi che esistono
		if c.ListaIncantesimi == nil {
			return "", nil
		}
		for _, id := range c.ListaIncantesimi.ComeClassi {
			esiste, err := rif.ClasseCatalogo(ctx, id)
			if err != nil {
				return "", err
			}
			if !esiste {
				return fmt.Sprintf("lista-incantesimi: %q non è una classe del catalogo", id), nil
			}
		}
		var dalCatalogo []string
		for _, id := range c.ListaIncantesimi.Incantesimi {
			if !strings.HasPrefix(id, prefissoContenuto) {
				dalCatalogo = append(dalCatalogo, id)
				continue
			}
			visibile, err := rif.ContenutoVisibile(ctx, id, tipoContenutoIncantesimo)
			if err != nil {
				return "", err
			}
			if !visibile {
				return fmt.Sprintf("lista-incantesimi: incantesimo %q non trovato", id), nil
			}
		}
		if len(dalCatalogo) > 0 {
			trovati, err := rif.IncantesimiCatalogo(ctx, dalCatalogo)
			if err != nil {
				return "", err
			}
			for _, id := range dalCatalogo {
				if !trovati[id] {
					return fmt.Sprintf("lista-incantesimi: incantesimo %q non trovato", id), nil
				}
			}
		}
		return "", nil
	}
}

// validaOpzioni controlla i gruppi di opzioni di una classe o di una
// sottoclasse di un utente (chiave: opzioni-di-classe o
// opzioni-di-sottoclasse): nomi unici, quante ne spettano (per livello o con
// una formula), e opzioni richieste (per nome o per id) che stanno nello
// stesso gruppo.
func validaOpzioni(chiave string, gruppi []GruppoOpzioniClasse) string {
	nomiGruppi := map[string]bool{}
	for _, g := range gruppi {
		nome := strings.ToLower(strings.TrimSpace(g.Nome))
		if nome == "" {
			return chiave + ": un gruppo è senza nome"
		}
		if nomiGruppi[nome] {
			return fmt.Sprintf("%s: il gruppo %q compare più di una volta", chiave, g.Nome)
		}
		nomiGruppi[nome] = true
		if len(g.NumeroPerLivello) == 0 && g.FormulaNumero == nil {
			return fmt.Sprintf("%s: in %q manca quante opzioni spettano (numero-per-livello o formula-numero)", chiave, g.Nome)
		}
		noti := map[string]bool{}
		for _, o := range g.Opzioni {
			n := strings.ToLower(strings.TrimSpace(o.Nome))
			if n == "" {
				return fmt.Sprintf("%s: in %q c'è un'opzione senza nome", chiave, g.Nome)
			}
			if noti[n] {
				return fmt.Sprintf("%s: in %q l'opzione %q compare più di una volta", chiave, g.Nome, o.Nome)
			}
			noti[n] = true
			if o.ID != "" {
				noti[strings.ToLower(o.ID)] = true
			}
		}
		for _, o := range g.Opzioni {
			for _, r := range o.IDOpzioniRichieste {
				if !noti[strings.ToLower(strings.TrimSpace(r))] {
					return fmt.Sprintf("%s: %q richiede %q, che non è un'opzione di %q", chiave, o.Nome, r, g.Nome)
				}
			}
		}
	}
	return ""
}

// assegnaIdentificativiOpzioni dà a gruppi e opzioni gli id che il catalogo
// ricava dai nomi (<contenuto>-opzioni-<nome>, <contenuto>-opzione-<nome>) e
// porta le opzioni richieste, indicate per nome o con l'id di prima, agli id
// nuovi.
func assegnaIdentificativiOpzioni(id string, gruppi interface{}) {
	for _, g := range vociDi(gruppi) {
		nome, _ := g["nome"].(string)
		g["id"] = fmt.Sprintf("%s-opzioni-%s", id, common.SlugNome(nome))
		nuovi := map[string]string{} // nome o id di prima, in minuscolo → id nuovo
		opzioni := vociDi(g["opzioni"])
		for _, o := range opzioni {
			nomeOpzione, _ := o["nome"].(string)
			nuovo := fmt.Sprintf("%s-opzione-%s", id, common.SlugNome(nomeOpzione))
			if vecchio, _ := o["id"].(string); vecchio != "" {
				nuovi[strings.ToLower(vecchio)] = nuovo
			}
			nuovi[strings.ToLower(strings.TrimSpace(nomeOpzione))] = nuovo
			o["id"] = nuovo
		}
		for _, o := range opzioni {
			richieste, _ := o["id-opzioni-richieste"].([]interface{})
			for i, r := range richieste {
				if s, ok := r.(string); ok {
					if nuovo, ok := nuovi[strings.ToLower(strings.TrimSpace(s))]; ok {
						richieste[i] = nuovo
					}
				}
			}
		}
	}
}

// AssegnaIdentificativiClasse fa per una classe creata da un utente ciò che
// AssegnaIdentificativiSottoclasse fa per una sottoclasse.
func AssegnaIdentificativiClasse() func(ctx context.Context, id string, dati json.RawMessage) (json.RawMessage, error) {
	return assegnaIdentificativi("proprietà-di-classe", sorgenteClasse)
}

// AssegnaIdentificativiSottoclasse dà ai privilegi e alle risorse di una
// sottoclasse creata da un utente gli identificativi interni che nel catalogo
// genera la pipeline, e scrive in ogni privilegio la sua sorgente: la
// sottoclasse stessa (la forma di contenuti.TipoRegistrato.Normalizza).
func AssegnaIdentificativiSottoclasse() func(ctx context.Context, id string, dati json.RawMessage) (json.RawMessage, error) {
	return assegnaIdentificativi("proprietà-di-sottoclasse", sorgenteSottoclasse)
}

func assegnaIdentificativi(proprietaLivelli, sorgente string) func(ctx context.Context, id string, dati json.RawMessage) (json.RawMessage, error) {
	return func(_ context.Context, id string, dati json.RawMessage) (json.RawMessage, error) {
		var doc map[string]interface{}
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.UseNumber()
		if err := decoder.Decode(&doc); err != nil {
			return nil, fmt.Errorf("classi.assegnaIdentificativi: %w", err)
		}
		assegnaIdentificativiLivelli(doc[proprietaLivelli])
		assegnaIdentificativiOpzioni(id, doc["opzioni-di-classe"])
		assegnaIdentificativiOpzioni(id, doc["opzioni-di-sottoclasse"])
		// come nel catalogo, ogni privilegio indica la classe o la
		// sottoclasse che lo dà (qui il contenuto stesso) e il livello a cui
		// si ottiene, che è quello del blocco in cui sta
		for _, l := range vociDi(doc[proprietaLivelli]) {
			for _, t := range vociDi(l["tratti-di-classe"]) {
				t["tipo-di-sorgente"] = sorgente
				t["id-dettaglio-sorgente"] = id
				if livello, ok := l["livello-classe"]; ok && livello != nil {
					t["livello"] = livello
				}
				// le scelte del privilegio hanno un id, a cui il personaggio risponde
				for n, s := range vociDi(t["scelte"]) {
					s["id"] = fmt.Sprintf("%v-scelta-%d", t["id"], n+1)
				}
			}
		}
		var out bytes.Buffer
		encoder := json.NewEncoder(&out)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(doc); err != nil {
			return nil, fmt.Errorf("classi.assegnaIdentificativi: %w", err)
		}
		return json.RawMessage(bytes.TrimSpace(out.Bytes())), nil
	}
}

func vociDi(v interface{}) []map[string]interface{} {
	elenco, _ := v.([]interface{})
	out := make([]map[string]interface{}, 0, len(elenco))
	for _, e := range elenco {
		if voce, ok := e.(map[string]interface{}); ok {
			out = append(out, voce)
		}
	}
	return out
}

// assegnaIdentificativiLivelli ricava gli id sempre dai nomi, con il livello
// in coda perché una risorsa ha una riga per livello (tratto-frenesia-3,
// risorsa-ire-1, valore-danni-dellira-1; -2, -3 per i nomi ripetuti allo
// stesso livello): un id già
// presente viene sostituito, così non può restare disallineato dal nome.
//
// I consumi di risorsa restano per nome, come nel catalogo: la risorsa che
// vale è quella del livello del personaggio, non una riga precisa. Solo un
// id-risorsa già indicato viene portato all'id nuovo della stessa risorsa.
func assegnaIdentificativiLivelli(livelli interface{}) {
	usati := map[string]bool{}
	precedenti := map[string]string{} // id che la voce aveva → id nuovo
	assegna := func(prefisso, livello string, voce map[string]interface{}) {
		nome, _ := voce["nome"].(string)
		base := common.SlugNome(nome)
		if base == "" {
			base = "senza-nome"
		}
		if livello != "" {
			base += "-" + livello
		}
		id := prefisso + base
		for n := 2; usati[id]; n++ {
			id = fmt.Sprintf("%s%s-%d", prefisso, base, n)
		}
		usati[id] = true
		if vecchio, _ := voce["id"].(string); vecchio != "" {
			precedenti[vecchio] = id
		}
		voce["id"] = id
	}
	for _, l := range vociDi(livelli) {
		livello := ""
		if n, ok := l["livello-classe"].(json.Number); ok {
			livello = n.String()
		}
		for _, t := range vociDi(l["tratti-di-classe"]) {
			assegna("tratto-", livello, t)
			for _, r := range vociDi(t["risorse"]) {
				assegna("risorsa-", livello, r)
			}
		}
		for _, r := range vociDi(l["risorse-di-classe"]) {
			assegna("risorsa-", livello, r)
		}
		for _, v := range vociDi(l["valori-di-classe"]) {
			assegna("valore-", livello, v)
		}
	}

	var consumi func(n interface{})
	consumi = func(n interface{}) {
		switch v := n.(type) {
		case map[string]interface{}:
			if consumo, ok := v["consumo-risorsa"].(map[string]interface{}); ok {
				if vecchio, _ := consumo["id-risorsa"].(string); vecchio != "" {
					if id, noto := precedenti[vecchio]; noto {
						consumo["id-risorsa"] = id
					}
				}
			}
			for _, figlio := range v {
				consumi(figlio)
			}
		case []interface{}:
			for _, figlio := range v {
				consumi(figlio)
			}
		}
	}
	consumi(livelli)
}
