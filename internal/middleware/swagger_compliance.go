// ============ MIDDLEWARE: swagger_compliance.go ============
package middleware

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	gorillaMux "github.com/gorilla/mux"
)

// le immagini dell'archivio (GET /immagini/{nome}) sono risposte binarie:
// senza un decodificatore la validazione le segnalerebbe come non conformi
func init() {
	for _, tipo := range []string{"image/png", "image/jpeg", "image/webp", "image/gif"} {
		openapi3filter.RegisterBodyDecoder(tipo, openapi3filter.FileBodyDecoder)
	}
}

// LoadOpenAPISpec carica e valida la specifica OpenAPI dal path indicato.
// Restituisce il documento e il router kin-openapi per il route-matching.
func LoadOpenAPISpec(path string) (*openapi3.T, routers.Router, error) {
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("impossibile caricare la specifica: %w", err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		return nil, nil, fmt.Errorf("specifica non valida: %w", err)
	}
	specRouter, err := gorillamux.NewRouter(doc)
	if err != nil {
		return nil, nil, fmt.Errorf("impossibile creare il router OpenAPI: %w", err)
	}
	return doc, specRouter, nil
}

// SwaggerCompliance restituisce una mux.MiddlewareFunc compatibile con
// router.Use() / subrouter.Use() di Gorilla Mux.
//
// Modalità di funzionamento (variabile d'ambiente OPENAPI_STRICT_MODE):
//   - "true"  → strict mode: risponde 500 se la response non è conforme
//   - default → log-only: logga la violazione senza alterare la risposta
func SwaggerCompliance(doc *openapi3.T, specRouter routers.Router) gorillaMux.MiddlewareFunc {
	strict := os.Getenv("OPENAPI_STRICT_MODE") == "true"

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Tentiamo il match della route sulla specifica OpenAPI
			route, pathParams, err := specRouter.FindRoute(r)
			if err != nil {
				// Endpoint non documentato nella spec: lasciamo passare
				log.Printf("[swagger-compliance] route non trovata per %s %s: %v", r.Method, r.URL.Path, err)
				next.ServeHTTP(w, r)
				return
			}

			// Registriamo la response tramite un recorder
			rec := &responseRecorder{
				headers: http.Header{},
				body:    &bytes.Buffer{},
				status:  http.StatusOK,
			}
			next.ServeHTTP(rec, r)

			// Costruiamo l'input di validazione
			input := &openapi3filter.ResponseValidationInput{
				RequestValidationInput: &openapi3filter.RequestValidationInput{
					Request:    r,
					PathParams: pathParams,
					Route:      route,
				},
				Status: rec.status,
				Header: rec.headers,
				Body:   io.NopCloser(bytes.NewReader(rec.body.Bytes())),
				Options: &openapi3filter.Options{
					IncludeResponseStatus: true,
				},
			}

			// Validazione della response
			if err := openapi3filter.ValidateResponse(r.Context(), input); err != nil {
				if strict {
					log.Printf("[swagger-compliance][STRICT] %s %s → violazione: %v", r.Method, r.URL.Path, err)
					http.Error(w, `{"error":"response non conforme alla specifica OpenAPI"}`, http.StatusInternalServerError)
					return
				}
				log.Printf("[swagger-compliance][WARN] %s %s → violazione: %v", r.Method, r.URL.Path, err)
			}

			// Inoltriamo la response originale al client
			for k, vals := range rec.headers {
				for _, v := range vals {
					w.Header().Add(k, v)
				}
			}
			w.WriteHeader(rec.status)
			w.Write(rec.body.Bytes())
		})
	}
}

// responseRecorder cattura status code, headers e body della response.
type responseRecorder struct {
	headers http.Header
	body    *bytes.Buffer
	status  int
}

func (r *responseRecorder) Header() http.Header        { return r.headers }
func (r *responseRecorder) WriteHeader(statusCode int)  { r.status = statusCode }
func (r *responseRecorder) Write(b []byte) (int, error) { return r.body.Write(b) }
func (r *responseRecorder) Flush() {
	// no-op: soddisfa http.Flusher per streaming/chunked responses
}

// AssertResponseCompliance è un helper pensato per i test: valida una response
// registrata (status, headers, body) contro la specifica OpenAPI.
// Restituisce un errore descrittivo se la response non è conforme, nil altrimenti.
func AssertResponseCompliance(
	doc *openapi3.T,
	specRouter routers.Router,
	r *http.Request,
	status int,
	headers http.Header,
	body []byte,
) error {
	route, pathParams, err := specRouter.FindRoute(r)
	if err != nil {
		return fmt.Errorf("route non trovata per %s %s: %w", r.Method, r.URL.Path, err)
	}

	input := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request:    r,
			PathParams: pathParams,
			Route:      route,
		},
		Status: status,
		Header: headers,
		Body:   io.NopCloser(bytes.NewReader(body)),
		Options: &openapi3filter.Options{
			IncludeResponseStatus: true,
		},
	}

	if err := openapi3filter.ValidateResponse(r.Context(), input); err != nil {
		return fmt.Errorf("response non conforme: %w", err)
	}
	return nil
}
