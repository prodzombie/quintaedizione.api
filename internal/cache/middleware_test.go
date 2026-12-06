package cache

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// cacheMemoria è una Cache in memoria che conta le scritture.
type cacheMemoria struct {
	voci      map[string][]byte
	scritture int
}

func (c *cacheMemoria) Get(_ context.Context, key string) ([]byte, error) { return c.voci[key], nil }
func (c *cacheMemoria) Set(_ context.Context, key string, value interface{}, _ time.Duration) error {
	c.scritture++
	b, err := json.Marshal(value)
	c.voci[key] = b
	return err
}
func (c *cacheMemoria) Delete(_ context.Context, key string) error       { delete(c.voci, key); return nil }
func (c *cacheMemoria) DeleteByPrefix(_ context.Context, _ string) error { return nil }
func (c *cacheMemoria) Exists(_ context.Context, key string) (bool, error) {
	_, ok := c.voci[key]
	return ok, nil
}

func TestEscludi_NonServeDallaCacheLeRisposteCheDipendonoDaChiChiama(t *testing.T) {
	mem := &cacheMemoria{voci: map[string][]byte{}}
	// l'handler risponde con il nome di chi chiama, come /rest/contenuti
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"chi":"` + r.Header.Get("X-Chi") + `"}`))
	})
	var xCache string
	chiama := func(h http.Handler, path, chi string) string {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Chi", chi)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		xCache = rec.Result().Header.Get("X-Cache")
		return rec.Body.String()
	}

	escluso := NewHTTPCacheMiddleware(mem, "rest", time.Minute).Escludi("/rest/contenuti").Middleware(handler)
	chiama(escluso, "/rest/contenuti?ambito=miei", "anna")
	if got := chiama(escluso, "/rest/contenuti?ambito=miei", "bruno"); got != `{"chi":"bruno"}` {
		t.Errorf("percorso escluso: bruno riceve %s", got)
	}
	if got := chiama(escluso, "/rest/contenuti/cu-1", "bruno"); got != `{"chi":"bruno"}` {
		t.Errorf("sotto-percorso escluso: bruno riceve %s", got)
	}
	if mem.scritture != 0 {
		t.Errorf("un percorso escluso è finito in cache (%d scritture)", mem.scritture)
	}

	if xCache != "" {
		t.Errorf("percorso escluso: X-Cache = %q, atteso assente", xCache)
	}

	// controprova: gli altri percorsi restano in cache, e lo dicono
	chiama(escluso, "/rest/mostri", "anna")
	if xCache != "MISS" {
		t.Errorf("prima lettura: X-Cache = %q, atteso MISS", xCache)
	}
	if got := chiama(escluso, "/rest/mostri", "bruno"); got != `{"chi":"anna"}` {
		t.Errorf("percorso non escluso: atteso il valore in cache, ricevuto %s", got)
	}
	if xCache != "HIT" {
		t.Errorf("seconda lettura: X-Cache = %q, atteso HIT", xCache)
	}
}

func TestSoloPercorsi_InCacheSoloIlCatalogo(t *testing.T) {
	mem := &cacheMemoria{voci: map[string][]byte{}}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"chi":"` + r.Header.Get("X-Chi") + `"}`))
	})
	chiama := func(h http.Handler, path, chi string) string {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Chi", chi)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Body.String()
	}
	h := NewHTTPCacheMiddleware(mem, "rest", time.Minute).SoloPercorsi("/rest/mostri", "/rest/incontri/budget-pe").Middleware(handler)
	// un endpoint personale che nessuno ha escluso: non va in cache
	chiama(h, "/rest/incontri/mostri?fonte=utenti", "anna")
	if got := chiama(h, "/rest/incontri/mostri?fonte=utenti", "bruno"); got != `{"chi":"bruno"}` {
		t.Errorf("percorso non in elenco: bruno riceve %s", got)
	}
	// un nome che inizia come uno in elenco non basta
	chiama(h, "/rest/mostriX", "anna")
	if got := chiama(h, "/rest/mostriX", "bruno"); got != `{"chi":"bruno"}` {
		t.Errorf("/rest/mostriX non è /rest/mostri: bruno riceve %s", got)
	}
	if mem.scritture != 0 {
		t.Errorf("percorsi non in elenco finiti in cache: %d scritture", mem.scritture)
	}
	// il percorso in elenco e i suoi sotto-percorsi sì
	chiama(h, "/rest/mostri/aboleth-dnd-2024", "anna")
	if got := chiama(h, "/rest/mostri/aboleth-dnd-2024", "bruno"); got != `{"chi":"anna"}` {
		t.Errorf("sotto-percorso in elenco: atteso il valore in cache, ricevuto %s", got)
	}
	chiama(h, "/rest/incontri/budget-pe", "anna")
	if got := chiama(h, "/rest/incontri/budget-pe", "bruno"); got != `{"chi":"anna"}` {
		t.Errorf("percorso in elenco: atteso il valore in cache, ricevuto %s", got)
	}
}
