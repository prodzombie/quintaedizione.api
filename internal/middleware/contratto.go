package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// Contratto pubblica la specifica OpenAPI caricata all'avvio (esito 79):
// GET /openapi.json. È pubblico come /health, perché un'applicazione deve
// poterlo leggere prima di avere le credenziali (il contratto dice anche come
// ottenerle), e serve a costruire i moduli dallo schema e a controllare i dati
// prima dell'invio. Il JSON si calcola una volta: la specifica non cambia
// mentre il server è acceso. L'ETag permette alle applicazioni di tenerlo in
// cache e chiederlo di nuovo solo se è cambiato.
//
// ordine (facoltativo, da OrdineProprieta): l'ordine in cui lo swagger scrive
// le proprietà di ogni schema. Il JSON le mette in ordine alfabetico; con
// l'ordine, ogni schema di components.schemas ha l'estensione `x-ordine`
// (l'elenco dei nomi), che i moduli generati dallo schema usano per mostrare
// i campi come li ha pensati chi ha scritto lo swagger (richiesta dell'utente
// del 5/12/2026). La specifica usata per la validazione non cambia.
func Contratto(doc *openapi3.T, ordine map[string][]string) (http.HandlerFunc, error) {
	corpo, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("contratto: %w", err)
	}
	if len(ordine) > 0 {
		if corpo, err = conOrdine(corpo, ordine); err != nil {
			return nil, fmt.Errorf("contratto: %w", err)
		}
	}
	somma := sha256.Sum256(corpo)
	etag := `"` + hex.EncodeToString(somma[:8]) + `"`
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "public, max-age=300")
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(corpo)
	}, nil
}

// conOrdine aggiunge `x-ordine` agli schemi del JSON del contratto.
func conOrdine(corpo []byte, ordine map[string][]string) ([]byte, error) {
	var d map[string]interface{}
	if err := json.Unmarshal(corpo, &d); err != nil {
		return nil, err
	}
	comp, _ := d["components"].(map[string]interface{})
	schemi, _ := comp["schemas"].(map[string]interface{})
	for nome, s := range schemi {
		schema, ok := s.(map[string]interface{})
		if !ok {
			continue
		}
		if elenco := ordineSchema(nome, schema, schemi, ordine, 0); len(elenco) > 0 {
			schema["x-ordine"] = elenco
		}
	}
	return json.Marshal(d)
}

// ordineSchema: l'ordine delle proprietà di uno schema; per uno schema fatto
// di allOf senza proprietà proprie, quello delle parti a cui rimanda.
func ordineSchema(nome string, schema map[string]interface{}, schemi map[string]interface{}, ordine map[string][]string, profondita int) []string {
	if elenco := ordine[nome]; len(elenco) > 0 || profondita > 5 {
		return elenco
	}
	parti, _ := schema["allOf"].([]interface{})
	var out []string
	visti := map[string]bool{}
	for _, p := range parti {
		parte, _ := p.(map[string]interface{})
		ref, _ := parte["$ref"].(string)
		if ref == "" {
			continue
		}
		nomeParte := ref[strings.LastIndex(ref, "/")+1:]
		sp, _ := schemi[nomeParte].(map[string]interface{})
		for _, x := range ordineSchema(nomeParte, sp, schemi, ordine, profondita+1) {
			if !visti[x] {
				visti[x] = true
				out = append(out, x)
			}
		}
	}
	return out
}

var (
	reSchemaYAML    = regexp.MustCompile(`^    ([A-Za-z0-9_]+):\s*$`)
	reProprietaYAML = regexp.MustCompile(`^        ([^\s:#][^:]*):`)
)

// OrdineProprieta legge dal file dello swagger l'ordine delle proprietà di
// ogni schema di components.schemas (kin-openapi le tiene in una mappa e
// l'ordine si perde). Un file che non si legge dà una mappa vuota.
func OrdineProprieta(percorso string) map[string][]string {
	out := map[string][]string{}
	dati, err := os.ReadFile(percorso)
	if err != nil {
		return out
	}
	var schema string
	inSchemi, inProprieta := false, false
	for _, riga := range strings.Split(strings.ReplaceAll(string(dati), "\r\n", "\n"), "\n") {
		switch {
		case strings.HasPrefix(riga, "  schemas:"):
			inSchemi = true
		case !inSchemi:
		case len(riga) > 2 && riga[0] == ' ' && riga[1] == ' ' && riga[2] != ' ' && !strings.HasPrefix(riga, "  #"):
			inSchemi = false // un'altra sezione di components
		case reSchemaYAML.MatchString(riga):
			schema, inProprieta = reSchemaYAML.FindStringSubmatch(riga)[1], false
		case riga == "      properties:":
			inProprieta = true
		case strings.HasPrefix(riga, "      ") && len(riga) > 6 && riga[6] != ' ':
			inProprieta = false
		case inProprieta && reProprietaYAML.MatchString(riga):
			out[schema] = append(out[schema], strings.Trim(reProprietaYAML.FindStringSubmatch(riga)[1], `'"`))
		}
	}
	return out
}
