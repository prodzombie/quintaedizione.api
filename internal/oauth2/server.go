package oauth2

import (
    "encoding/json"
    "net/http"
    "strings"
    "time"

    "quintaedizione.api/internal/utenti"
)

// ScopePrimaParte: lo scope dei client di prima parte (lo Studio), gli unici
// che possono chiedere un token per conto di un utente con il grant password
// e rinnovarlo (fase 6 dello Studio, decisione dell'utente del 5/12/2026).
const ScopePrimaParte = "prima-parte"

// Server gestisce gli endpoint OAuth2
type Server struct {
    clientStore  ClientStore
    tokenManager *TokenManager
    refreshStore RefreshTokenStore
    refreshTTL   time.Duration
    // userStore: gli utenti fisici, per il grant password (nil = grant non disponibile)
    userStore utenti.UserStore
    // refreshTTLUtenti: la durata del refresh token di un utente, più lunga
    // di quella dei client M2M perché sostiene una sessione dello Studio
    refreshTTLUtenti time.Duration
}

// ConUtenti abilita il grant password per i client di prima parte, con la
// durata del refresh token degli utenti.
func (s *Server) ConUtenti(us utenti.UserStore, refreshTTLUtenti time.Duration) *Server {
    s.userStore = us
    s.refreshTTLUtenti = refreshTTLUtenti
    if s.refreshTTLUtenti <= 0 {
        s.refreshTTLUtenti = s.refreshTTL
    }
    return s
}

func NewServer(clientStore ClientStore, tokenManager *TokenManager, refreshStore RefreshTokenStore, refreshTTL time.Duration) *Server {
    return &Server{
        clientStore:  clientStore,
        tokenManager: tokenManager,
        refreshStore: refreshStore,
        refreshTTL:   refreshTTL,
    }
}

func (s *Server) RegisterRoutes(router interface{ HandleFunc(string, http.HandlerFunc, ...string) *interface{} }) {
    // gorilla/mux non ha questa signature — vedi main.go
}

// HandleToken gestisce POST /oauth2/token.
// Implementa il grant client_credentials (RFC 6749 §4.4) e, come
// estensione, il grant refresh_token (RFC 6749 §6) — vedi la nota su
// TokenResponse.RefreshToken.
func (s *Server) HandleToken(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        writeOAuthError(w, http.StatusMethodNotAllowed, "invalid_request", "Metodo non supportato")
        return
    }

    if err := r.ParseForm(); err != nil {
        writeOAuthError(w, http.StatusBadRequest, "invalid_request", "Impossibile parsare il body")
        return
    }

    switch r.FormValue("grant_type") {
    case "client_credentials":
        s.handleClientCredentials(w, r)
    case "refresh_token":
        s.handleRefreshToken(w, r)
    case "password":
        s.handlePassword(w, r)
    default:
        writeOAuthError(w, http.StatusBadRequest, "unsupported_grant_type",
            "Grant supportati: client_credentials, refresh_token, password (solo client di prima parte)")
    }
}

// clientPrimaParte autentica il client della richiesta e verifica che sia di
// prima parte; scrive l'errore e restituisce false altrimenti.
func (s *Server) clientPrimaParte(w http.ResponseWriter, r *http.Request) bool {
    clientID, clientSecret := extractCredentials(r)
    if clientID == "" || clientSecret == "" {
        writeOAuthError(w, http.StatusUnauthorized, "invalid_client", "Credenziali del client mancanti")
        return false
    }
    client, err := s.clientStore.FindByID(r.Context(), clientID)
    if err != nil {
        writeOAuthError(w, http.StatusInternalServerError, "server_error", "Errore interno")
        return false
    }
    if client == nil || !s.clientStore.ValidateSecret(client, clientSecret) {
        writeOAuthError(w, http.StatusUnauthorized, "invalid_client", "Credenziali del client non valide")
        return false
    }
    if !HasScope(client.Scopes, ScopePrimaParte) {
        writeOAuthError(w, http.StatusUnauthorized, "unauthorized_client",
            "Il client non può chiedere token per conto degli utenti (manca lo scope prima-parte)")
        return false
    }
    return true
}

// handlePassword: il grant password (RFC 6749 §4.3), solo per i client di
// prima parte come lo Studio, che raccoglie email e password sulla sua pagina
// di accesso e tiene il token sul suo server. Stessi controlli del login
// della webui: utente attivo e approvato, password giusta e non scaduta.
func (s *Server) handlePassword(w http.ResponseWriter, r *http.Request) {
    if s.userStore == nil {
        writeOAuthError(w, http.StatusBadRequest, "unsupported_grant_type", "Grant password non disponibile")
        return
    }
    if !s.clientPrimaParte(w, r) {
        return
    }
    email, password := strings.TrimSpace(r.FormValue("username")), r.FormValue("password")
    if email == "" || password == "" {
        writeOAuthError(w, http.StatusBadRequest, "invalid_request", "username (email) e password sono obbligatori")
        return
    }
    u, err := s.userStore.FindByEmail(r.Context(), email)
    if err != nil {
        writeOAuthError(w, http.StatusInternalServerError, "server_error", "Errore interno")
        return
    }
    // u == nil copre sia "non esiste" sia "non ancora approvato o revocato"
    if u == nil || !s.userStore.ValidatePassword(u, password) {
        writeOAuthError(w, http.StatusUnauthorized, "invalid_grant", "Credenziali non valide o utente non ancora approvato")
        return
    }
    if time.Now().After(u.PasswordScadeIl) {
        writeOAuthError(w, http.StatusUnauthorized, "invalid_grant", "Credenziali scadute: chiedi a un amministratore di rigenerarle")
        return
    }
    tokenResp, err := s.tokenManager.Generate("utente", u.ID, u.Scopes, u.Tier)
    if err != nil {
        writeOAuthError(w, http.StatusInternalServerError, "server_error", "Errore generazione token")
        return
    }
    refresh, err := s.refreshStore.Issue(r.Context(), "utente", u.ID, s.refreshTTLUtenti)
    if err != nil {
        writeOAuthError(w, http.StatusInternalServerError, "server_error", "Errore generazione refresh token")
        return
    }
    tokenResp.RefreshToken = refresh
    writeTokenResponse(w, tokenResp)
}

func (s *Server) handleClientCredentials(w http.ResponseWriter, r *http.Request) {
    // Leggi client_id e client_secret
    // Supporta sia Basic Auth che form body (entrambi validi per OAuth2)
    clientID, clientSecret := extractCredentials(r)
    if clientID == "" || clientSecret == "" {
        writeOAuthError(w, http.StatusUnauthorized, "invalid_client",
            "Credenziali mancanti")
        return
    }

    // Recupera il client dal DB
    client, err := s.clientStore.FindByID(r.Context(), clientID)
    if err != nil {
        writeOAuthError(w, http.StatusInternalServerError, "server_error",
            "Errore interno")
        return
    }
    if client == nil {
        writeOAuthError(w, http.StatusUnauthorized, "invalid_client",
            "Client non trovato o non attivo")
        return
    }

    // Valida il secret
    if !s.clientStore.ValidateSecret(client, clientSecret) {
        writeOAuthError(w, http.StatusUnauthorized, "invalid_client",
            "Credenziali non valide")
        return
    }

    // Determina gli scope richiesti
    // Se non specificati usa quelli del client
    requestedScope := r.FormValue("scope")
    scopes := client.Scopes
    if requestedScope != "" {
        // Valida che gli scope richiesti siano un subset di quelli autorizzati
        requested := strings.Split(requestedScope, " ")
        scopes = filterScopes(requested, client.Scopes)
        if len(scopes) == 0 {
            writeOAuthError(w, http.StatusBadRequest, "invalid_scope",
                "Scope non autorizzati per questo client")
            return
        }
    }

    s.issueTokens(w, r, "client", clientID, scopes, client.Tier)
}

func (s *Server) handleRefreshToken(w http.ResponseWriter, r *http.Request) {
    presented := r.FormValue("refresh_token")
    if presented == "" {
        writeOAuthError(w, http.StatusBadRequest, "invalid_request", "refresh_token mancante")
        return
    }

    newRefreshToken, ownerType, ownerID, err := s.refreshStore.Rotate(r.Context(), presented, s.refreshTTL)
    if err != nil {
        writeOAuthError(w, http.StatusUnauthorized, "invalid_grant", "Refresh token non valido, scaduto o revocato")
        return
    }

    // Il token di un utente si rinnova solo con le credenziali di un client
    // di prima parte (lo Studio, fase 6), con gli scope e il tier attuali
    // dell'utente; quello di un client M2M come prima.
    if ownerType == "utente" {
        if s.userStore == nil || !s.clientPrimaParte(w, r) {
            if s.userStore == nil {
                writeOAuthError(w, http.StatusUnauthorized, "invalid_grant", "Refresh token non valido per questo endpoint")
            }
            return
        }
        u, err := s.userStore.FindByID(r.Context(), ownerID)
        if err != nil {
            writeOAuthError(w, http.StatusInternalServerError, "server_error", "Errore interno")
            return
        }
        if u == nil || !u.Attivo {
            writeOAuthError(w, http.StatusUnauthorized, "invalid_grant", "Utente non trovato o non più attivo")
            return
        }
        tokenResp, err := s.tokenManager.Generate("utente", u.ID, u.Scopes, u.Tier)
        if err != nil {
            writeOAuthError(w, http.StatusInternalServerError, "server_error", "Errore generazione token")
            return
        }
        // il token ruotato ha la durata dei client: per un utente se ne
        // emette uno con la sua durata al posto di quello
        _ = s.refreshStore.Revoke(r.Context(), newRefreshToken)
        refresh, err := s.refreshStore.Issue(r.Context(), "utente", u.ID, s.refreshTTLUtenti)
        if err != nil {
            writeOAuthError(w, http.StatusInternalServerError, "server_error", "Errore generazione refresh token")
            return
        }
        tokenResp.RefreshToken = refresh
        writeTokenResponse(w, tokenResp)
        return
    }
    if ownerType != "client" {
        writeOAuthError(w, http.StatusUnauthorized, "invalid_grant", "Refresh token non valido per questo endpoint")
        return
    }

    client, err := s.clientStore.FindByID(r.Context(), ownerID)
    if err != nil {
        writeOAuthError(w, http.StatusInternalServerError, "server_error", "Errore interno")
        return
    }
    if client == nil {
        writeOAuthError(w, http.StatusUnauthorized, "invalid_grant", "Client non trovato o non più attivo")
        return
    }

    tokenResp, err := s.tokenManager.Generate(ownerType, ownerID, client.Scopes, client.Tier)
    if err != nil {
        writeOAuthError(w, http.StatusInternalServerError, "server_error", "Errore generazione token")
        return
    }
    tokenResp.RefreshToken = newRefreshToken

    writeTokenResponse(w, tokenResp)
}

// issueTokens genera l'access token e, in aggiunta al flusso RFC standard,
// un refresh token (vedi TokenResponse.RefreshToken).
func (s *Server) issueTokens(w http.ResponseWriter, r *http.Request, ownerType, ownerID string, scopes []string, tier string) {
    tokenResp, err := s.tokenManager.Generate(ownerType, ownerID, scopes, tier)
    if err != nil {
        writeOAuthError(w, http.StatusInternalServerError, "server_error",
            "Errore generazione token")
        return
    }

    refreshToken, err := s.refreshStore.Issue(r.Context(), ownerType, ownerID, s.refreshTTL)
    if err != nil {
        writeOAuthError(w, http.StatusInternalServerError, "server_error",
            "Errore generazione refresh token")
        return
    }
    tokenResp.RefreshToken = refreshToken

    writeTokenResponse(w, tokenResp)
}

func writeTokenResponse(w http.ResponseWriter, tokenResp *TokenResponse) {
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Cache-Control", "no-store")
    w.Header().Set("Pragma", "no-cache")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(tokenResp)
}

// extractCredentials estrae client_id e client_secret
// prima da Authorization: Basic, poi dal form body
func extractCredentials(r *http.Request) (string, string) {
    // Basic Auth
    if clientID, clientSecret, ok := r.BasicAuth(); ok {
        return clientID, clientSecret
    }

    // Form body
    return r.FormValue("client_id"), r.FormValue("client_secret")
}

// filterScopes restituisce solo gli scope richiesti che il client possiede
func filterScopes(requested, authorized []string) []string {
    authSet := make(map[string]bool, len(authorized))
    for _, s := range authorized {
        authSet[s] = true
        // "read:all" autorizza tutti gli scope "read:*"
        if s == "read:all" {
            authSet["read:all"] = true
        }
    }

    var result []string
    for _, s := range requested {
        if authSet[s] || authSet["read:all"] {
            result = append(result, s)
        }
    }
    return result
}

func writeOAuthError(w http.ResponseWriter, status int, code, description string) {
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Cache-Control", "no-store")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(TokenErrorResponse{
        Error:            code,
        ErrorDescription: description,
    })
}