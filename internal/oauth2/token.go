package oauth2

import (
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

// Claims rappresenta il payload del JWT. OwnerType/OwnerID identificano il
// "consumer" autenticato — un client OAuth2 M2M (owner_type="client") o un
// utente fisico (owner_type="utente", vedi internal/utenti) — sostituendo
// il precedente ClientID, che assumeva un solo tipo di consumer possibile.
type Claims struct {
    OwnerType string   `json:"owner_type"`
    OwnerID   string   `json:"owner_id"`
    Scopes    []string `json:"scopes"`
    Tier      string   `json:"tier"`
    jwt.RegisteredClaims
}

// TokenResponse è la response del POST /oauth2/token
// conforme alla spec OAuth2 RFC 6749
type TokenResponse struct {
    AccessToken string `json:"access_token"`
    TokenType   string `json:"token_type"`
    ExpiresIn   int    `json:"expires_in"`
    Scope       string `json:"scope"`
    // RefreshToken è un'estensione rispetto alla RFC 6749 (che non prevede
    // refresh token per client_credentials, dato che il client può sempre
    // riautenticarsi con client_id/secret): qui serve esplicitamente per
    // evitare che un'applicazione debba ripresentare il client_secret a ogni
    // rinnovo; per gli utenti (grant password dei client di prima parte, lo
    // Studio) sostiene la sessione.
    RefreshToken string `json:"refresh_token,omitempty"`
}

// TokenErrorResponse è la response di errore OAuth2
type TokenErrorResponse struct {
    Error            string `json:"error"`
    ErrorDescription string `json:"error_description"`
}

// TokenManager gestisce generazione e validazione JWT
type TokenManager struct {
    secretKey []byte
    ttl       time.Duration
    issuer    string
}

func NewTokenManager(secretKey string, ttl time.Duration, issuer string) *TokenManager {
    return &TokenManager{
        secretKey: []byte(secretKey),
        ttl:       ttl,
        issuer:    issuer,
    }
}

// Generate genera un nuovo JWT per il consumer (client M2M o utente fisico).
func (tm *TokenManager) Generate(ownerType, ownerID string, scopes []string, tier string) (*TokenResponse, error) {
    now := time.Now()
    expiresAt := now.Add(tm.ttl)

    // Genera un jti univoco
    jti, err := generateJTI()
    if err != nil {
        return nil, fmt.Errorf("Generate jti: %w", err)
    }

    claims := Claims{
        OwnerType: ownerType,
        OwnerID:   ownerID,
        Scopes:    scopes,
        Tier:      tier,
        RegisteredClaims: jwt.RegisteredClaims{
            Issuer:    tm.issuer,
            Subject:   ownerID,
            IssuedAt:  jwt.NewNumericDate(now),
            ExpiresAt: jwt.NewNumericDate(expiresAt),
            NotBefore: jwt.NewNumericDate(now),
            ID:        jti,
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    signed, err := token.SignedString(tm.secretKey)
    if err != nil {
        return nil, fmt.Errorf("Generate sign: %w", err)
    }

    // Costruisci scope string (es: "read:all read:incantesimi")
    scopeStr := ""
    for i, s := range scopes {
        if i > 0 {
            scopeStr += " "
        }
        scopeStr += s
    }

    return &TokenResponse{
        AccessToken: signed,
        TokenType:   "Bearer",
        ExpiresIn:   int(tm.ttl.Seconds()),
        Scope:       scopeStr,
    }, nil
}

// Validate valida un JWT e restituisce i claims
func (tm *TokenManager) Validate(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(
        tokenString,
        &Claims{},
        func(token *jwt.Token) (interface{}, error) {
            // Verifica che l'algoritmo sia quello atteso
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fmt.Errorf("algoritmo non atteso: %v", token.Header["alg"])
            }
            return tm.secretKey, nil
        },
        jwt.WithIssuer(tm.issuer),
        jwt.WithExpirationRequired(),
    )
    if err != nil {
        return nil, fmt.Errorf("Validate parse: %w", err)
    }

    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, fmt.Errorf("Validate: token non valido")
    }

    return claims, nil
}

func generateJTI() (string, error) {
    b := make([]byte, 16)
    if _, err := rand.Read(b); err != nil {
        return "", err
    }
    return hex.EncodeToString(b), nil
}