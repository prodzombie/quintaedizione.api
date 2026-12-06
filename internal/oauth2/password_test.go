package oauth2

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"quintaedizione.api/internal/utenti"
)

// Grant password e rinnovo del token di un utente (fase 6 dello Studio):
// solo per i client con lo scope prima-parte, con i controlli del login.

type clientFinti map[string]*Client

func (c clientFinti) FindByID(_ context.Context, id string) (*Client, error) { return c[id], nil }
func (c clientFinti) FindByIDAny(_ context.Context, id string) (*Client, error) {
	return c[id], nil
}
func (c clientFinti) ValidateSecret(cl *Client, s string) bool                { return cl.Secret == s }
func (c clientFinti) RegisterClient(context.Context, string, string) (string, error) { return "", nil }
func (c clientFinti) ApproveClient(context.Context, string) (string, error)          { return "", nil }
func (c clientFinti) RejectClient(context.Context, string) error                     { return nil }
func (c clientFinti) RevokeClient(context.Context, string) error                     { return nil }
func (c clientFinti) ReactivateClient(context.Context, string) error                 { return nil }
func (c clientFinti) ListPending(context.Context) ([]Client, error)                  { return nil, nil }
func (c clientFinti) ListAll(context.Context) ([]Client, error)                      { return nil, nil }

type utentiFinti struct {
	utenti.UserStore
	per map[string]*utenti.Utente // per email
}

func (u utentiFinti) FindByEmail(_ context.Context, email string) (*utenti.Utente, error) {
	if x := u.per[strings.ToLower(email)]; x != nil && x.Attivo {
		return x, nil
	}
	return nil, nil
}
func (u utentiFinti) FindByID(_ context.Context, id string) (*utenti.Utente, error) {
	for _, x := range u.per {
		if x.ID == id {
			return x, nil
		}
	}
	return nil, nil
}
func (u utentiFinti) ValidatePassword(x *utenti.Utente, p string) bool { return x.PasswordHash == p }

type refreshFinti struct{ per map[string][2]string }

func (r *refreshFinti) Issue(_ context.Context, tipo, id string, _ time.Duration) (string, error) {
	t := "rt-" + id + "-" + time.Now().Format("150405.000000000")
	r.per[t] = [2]string{tipo, id}
	return t, nil
}
func (r *refreshFinti) Rotate(ctx context.Context, t string, ttl time.Duration) (string, string, string, error) {
	o, ok := r.per[t]
	if !ok {
		return "", "", "", errors.New("non valido")
	}
	delete(r.per, t)
	n, _ := r.Issue(ctx, o[0], o[1], ttl)
	return n, o[0], o[1], nil
}
func (r *refreshFinti) Revoke(_ context.Context, t string) error { delete(r.per, t); return nil }

func TestGrantPassword_PrimaParte(t *testing.T) {
	tm := NewTokenManager("segreto-di-prova", time.Hour, "prova")
	cs := clientFinti{
		"studio": {ID: "studio", Secret: "s1", Scopes: []string{"read:all", ScopePrimaParte}, Attivo: true, Tier: "admin"},
		"altro":  {ID: "altro", Secret: "s2", Scopes: []string{"read:all"}, Attivo: true, Tier: "base"},
	}
	us := utentiFinti{per: map[string]*utenti.Utente{
		"ada@prova.it":  {ID: "utn_ada", Email: "ada@prova.it", PasswordHash: "giusta", Attivo: true, Tier: "studio", Scopes: []string{}, PasswordScadeIl: time.Now().Add(time.Hour)},
		"vec@prova.it":  {ID: "utn_vec", Email: "vec@prova.it", PasswordHash: "giusta", Attivo: true, Tier: "base", PasswordScadeIl: time.Now().Add(-time.Minute)},
		"spen@prova.it": {ID: "utn_spen", Email: "spen@prova.it", PasswordHash: "giusta", Attivo: false},
	}}
	rs := &refreshFinti{per: map[string][2]string{}}
	srv := NewServer(cs, tm, rs, time.Hour).ConUtenti(us, 30*24*time.Hour)

	chiedi := func(client, segreto string, v url.Values) (int, map[string]any) {
		req := httptest.NewRequest(http.MethodPost, "/oauth2/token", strings.NewReader(v.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.SetBasicAuth(client, segreto)
		rec := httptest.NewRecorder()
		srv.HandleToken(rec, req)
		var out map[string]any
		json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	pw := func(email, password string) url.Values {
		return url.Values{"grant_type": {"password"}, "username": {email}, "password": {password}}
	}

	codice, out := chiedi("studio", "s1", pw("ada@prova.it", "giusta"))
	if codice != http.StatusOK || out["access_token"] == nil || out["refresh_token"] == nil {
		t.Fatalf("grant password dallo Studio: %d %v", codice, out)
	}
	claims, err := tm.Validate(out["access_token"].(string))
	if err != nil || claims.OwnerType != "utente" || claims.OwnerID != "utn_ada" || claims.Tier != "studio" {
		t.Fatalf("token dell'utente: %+v %v", claims, err)
	}
	for nome, caso := range map[string]struct {
		client, segreto string
		v               url.Values
		codice          int
	}{
		"client senza prima-parte": {"altro", "s2", pw("ada@prova.it", "giusta"), http.StatusUnauthorized},
		"segreto del client errato": {"studio", "no", pw("ada@prova.it", "giusta"), http.StatusUnauthorized},
		"password sbagliata":        {"studio", "s1", pw("ada@prova.it", "sbagliata"), http.StatusUnauthorized},
		"password scaduta":          {"studio", "s1", pw("vec@prova.it", "giusta"), http.StatusUnauthorized},
		"utente non attivo":         {"studio", "s1", pw("spen@prova.it", "giusta"), http.StatusUnauthorized},
		"senza email":               {"studio", "s1", pw("", "giusta"), http.StatusBadRequest},
	} {
		if c, o := chiedi(caso.client, caso.segreto, caso.v); c != caso.codice {
			t.Errorf("%s: %d %v, atteso %d", nome, c, o, caso.codice)
		}
	}

	// rinnovo del token dell'utente: solo con le credenziali del client di prima parte
	rinnovo := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {out["refresh_token"].(string)}}
	codice, out2 := chiedi("studio", "s1", rinnovo)
	if codice != http.StatusOK || out2["access_token"] == nil {
		t.Fatalf("rinnovo dallo Studio: %d %v", codice, out2)
	}
	rinnovo = url.Values{"grant_type": {"refresh_token"}, "refresh_token": {out2["refresh_token"].(string)}}
	if c, o := chiedi("altro", "s2", rinnovo); c != http.StatusUnauthorized {
		t.Errorf("rinnovo da un client senza prima-parte: %d %v", c, o)
	}
}
