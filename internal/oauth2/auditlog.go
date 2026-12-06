package oauth2

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"
)

// AuditLogger registra ogni chiamata autenticata su /rest/* (chi, quando,
// endpoint, metodo, esito), interrogabile dall'admin — più dettagliato del
// contatore aggregato giornaliero (oauth2_uso_giornaliero), che resta per
// il rate limiting.
type AuditLogger struct {
	db *sql.DB
}

func NewAuditLogger(db *sql.DB) *AuditLogger {
	return &AuditLogger{db: db}
}

func (a *AuditLogger) Log(ctx context.Context, ownerType, ownerID, metodo, endpoint string, statusCode int) error {
	_, err := a.db.ExecContext(ctx, `
		INSERT INTO chiamate_log (owner_type, owner_id, metodo, endpoint, status_code)
		VALUES ($1, $2, $3, $4, $5)
	`, ownerType, ownerID, metodo, endpoint, statusCode)
	if err != nil {
		return fmt.Errorf("Log: %w", err)
	}
	return nil
}

// VoceLog è una riga di chiamate_log, per la dashboard admin.
type VoceLog struct {
	OwnerType  string
	OwnerID    string
	Metodo     string
	Endpoint   string
	StatusCode int
	CreatoIl   time.Time
	// Identificativo è il campo pensato per la visualizzazione admin:
	// client_id per i client M2M (coincide con OwnerID), email per gli
	// utenti fisici (OwnerID è per loro un id opaco non leggibile).
	Identificativo string
}

// Find restituisce le ultime chiamate, filtrabili per owner (owner_type/
// owner_id opzionali: stringa vuota = nessun filtro su quel campo).
func (a *AuditLogger) Find(ctx context.Context, ownerType, ownerID string, limit int) ([]VoceLog, error) {
	query := `
		SELECT cl.owner_type, cl.owner_id, cl.metodo, cl.endpoint, cl.status_code, cl.creato_il,
			CASE WHEN cl.owner_type = 'utente' THEN COALESCE(u.email, cl.owner_id) ELSE cl.owner_id END AS identificativo
		FROM chiamate_log cl
		LEFT JOIN utenti u ON cl.owner_type = 'utente' AND u.id = cl.owner_id
		WHERE 1=1`
	var args []interface{}
	if ownerType != "" {
		args = append(args, ownerType)
		query += fmt.Sprintf(" AND cl.owner_type = $%d", len(args))
	}
	if ownerID != "" {
		args = append(args, ownerID)
		query += fmt.Sprintf(" AND cl.owner_id = $%d", len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY cl.creato_il DESC LIMIT $%d", len(args))

	rows, err := a.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("Find: %w", err)
	}
	defer rows.Close()

	var result []VoceLog
	for rows.Next() {
		var v VoceLog
		if err := rows.Scan(&v.OwnerType, &v.OwnerID, &v.Metodo, &v.Endpoint, &v.StatusCode, &v.CreatoIl, &v.Identificativo); err != nil {
			return nil, fmt.Errorf("Find scan: %w", err)
		}
		result = append(result, v)
	}
	return result, nil
}

// Purge elimina le righe di chiamate_log precedenti a primaDi — usata per
// applicare una retention massima (1 mese, vedi cmd/server/main.go), dato
// che il log per-chiamata è pensato per audit a breve termine, non per uno
// storico illimitato.
func (a *AuditLogger) Purge(ctx context.Context, primaDi time.Time) (int64, error) {
	res, err := a.db.ExecContext(ctx, `DELETE FROM chiamate_log WHERE creato_il < $1`, primaDi)
	if err != nil {
		return 0, fmt.Errorf("Purge: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("Purge rows affected: %w", err)
	}
	return n, nil
}

// statusRecorder cattura lo status code scritto dall'handler a valle, per
// poterlo registrare nel log dopo che la risposta è stata inviata.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// AuditLogMiddleware registra ogni richiesta autenticata su /rest/* dopo
// che è stata gestita. Va applicato DOPO Authenticate. La scrittura è
// asincrona (goroutine): non deve rallentare la risposta né farla fallire
// se il log fallisce.
type AuditLogMiddleware struct {
	logger *AuditLogger
}

func NewAuditLogMiddleware(logger *AuditLogger) *AuditLogMiddleware {
	return &AuditLogMiddleware{logger: logger}
}

func (m *AuditLogMiddleware) Log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		claims := GetClaims(r)
		if claims == nil {
			return
		}
		ownerType, ownerID, metodo, endpoint, status := claims.OwnerType, claims.OwnerID, r.Method, r.URL.Path, rec.status
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := m.logger.Log(ctx, ownerType, ownerID, metodo, endpoint, status); err != nil {
				log.Printf("WARN AuditLogMiddleware: %v", err)
			}
		}()
	})
}
