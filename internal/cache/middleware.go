package cache

import (
    "encoding/json"
    "log"
    "net/http"
    "strings"
    "time"
)

// HTTPCacheMiddleware è un middleware che cachea le response delle GET
type HTTPCacheMiddleware struct {
    cache    Cache
    ttl      time.Duration
    resource string
    esclusi  []string
    // ammessi: se non è vuoto, solo questi percorsi vanno in cache
    ammessi []string
}

// Escludi toglie dalla cache i percorsi che iniziano con uno dei prefissi.
// La chiave della cache è la sola URL: una risposta che dipende da chi
// chiama (es. /rest/contenuti, che restituisce i contenuti privati del
// proprietario) verrebbe servita anche agli altri.
func (m *HTTPCacheMiddleware) Escludi(prefissi ...string) *HTTPCacheMiddleware {
    m.esclusi = append(m.esclusi, prefissi...)
    return m
}

// SoloPercorsi limita la cache ai percorsi indicati e ai loro sotto-percorsi
// ("/rest/mostri" vale per /rest/mostri e /rest/mostri/{id}, non per
// /rest/mostriX). Chi non è in elenco non va in cache: un endpoint nuovo la
// cui risposta dipende da chi chiama è al sicuro anche se nessuno si ricorda
// di escluderlo, che con l'esclusione a mano era il rischio (esito 33).
func (m *HTTPCacheMiddleware) SoloPercorsi(percorsi ...string) *HTTPCacheMiddleware {
    m.ammessi = append(m.ammessi, percorsi...)
    return m
}

// inCache dice se il percorso va in cache.
func (m *HTTPCacheMiddleware) inCache(percorso string) bool {
    for _, p := range m.esclusi {
        if strings.HasPrefix(percorso, p) {
            return false
        }
    }
    if len(m.ammessi) == 0 {
        return true
    }
    for _, p := range m.ammessi {
        if percorso == p || strings.HasPrefix(percorso, strings.TrimSuffix(p, "/")+"/") {
            return true
        }
    }
    return false
}

func NewHTTPCacheMiddleware(cache Cache, resource string, ttl time.Duration) *HTTPCacheMiddleware {
    return &HTTPCacheMiddleware{
        cache:    cache,
        ttl:      ttl,
        resource: resource,
    }
}

// Middleware restituisce il middleware da usare con gorilla/mux
func (m *HTTPCacheMiddleware) Middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Solo le GET vengono cachate
        if r.Method != http.MethodGet {
            next.ServeHTTP(w, r)
            return
        }
        if !m.inCache(r.URL.Path) {
            next.ServeHTTP(w, r)
            return
        }

        // Costruisci la chiave cache dalla URL completa (path + query string)
        cacheKey := BuildKey(m.resource, r.URL.RequestURI())

        // Prova a leggere dalla cache
        cached, err := m.cache.Get(r.Context(), cacheKey)
        if err != nil {
            log.Printf("WARN cache.Get [%s]: %v", cacheKey, err)
        }

        if cached != nil {
            // Cache HIT — restituisci direttamente
            w.Header().Set("Content-Type", "application/json")
            w.Header().Set("X-Cache", "HIT")
            w.WriteHeader(http.StatusOK)
            w.Write(cached)
            return
        }

        // Cache MISS — esegui l'handler e intercetta la response. L'header
        // va impostato prima: dopo che l'handler ha scritto è troppo tardi.
        w.Header().Set("X-Cache", "MISS")
        rw := newResponseWriter(w)
        next.ServeHTTP(rw, r)

        // Salva in cache solo le response 200 OK
        if rw.statusCode == http.StatusOK && len(rw.body) > 0 {
            if err := m.cache.Set(r.Context(), cacheKey, json.RawMessage(rw.body), m.ttl); err != nil {
                log.Printf("WARN cache.Set [%s]: %v", cacheKey, err)
            }
        }
    })
}

// responseWriter è un wrapper che intercetta la response
type responseWriter struct {
    http.ResponseWriter
    statusCode int
    body       []byte
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
    return &responseWriter{
        ResponseWriter: w,
        statusCode:     http.StatusOK,
    }
}

func (rw *responseWriter) WriteHeader(statusCode int) {
    rw.statusCode = statusCode
    rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
    rw.body = append(rw.body, b...)
    return rw.ResponseWriter.Write(b)
}