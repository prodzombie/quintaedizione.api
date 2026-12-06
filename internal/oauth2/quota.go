package oauth2

import (
	"context"
	"database/sql"
	"fmt"
)

// QuotaChecker verifica ed incrementa il conteggio giornaliero di chiamate
// per client, applicando il limite della sua fascia (tier). Il contatore
// vive in Postgres (non Redis): incremento atomico via UPSERT, nessuna
// dipendenza aggiuntiva.
type QuotaChecker struct {
	db *sql.DB
}

func NewQuotaChecker(db *sql.DB) *QuotaChecker {
	return &QuotaChecker{db: db}
}

// CheckAndIncrement incrementa atomicamente il contatore del giorno
// corrente per il consumer (client M2M o utente fisico) e restituisce se
// la richiesta è ammessa (il limite del tier non è ancora superato), il
// limite applicato (nil = illimitato) e il conteggio aggiornato.
func (q *QuotaChecker) CheckAndIncrement(ctx context.Context, ownerType, ownerID, tier string) (allowed bool, limite *int, conteggio int, err error) {
	var limiteGiornaliero sql.NullInt32
	err = q.db.QueryRowContext(ctx, `
		SELECT limite_giornaliero FROM oauth2_tiers WHERE nome = $1
	`, tier).Scan(&limiteGiornaliero)
	if err != nil {
		return false, nil, 0, fmt.Errorf("CheckAndIncrement tier: %w", err)
	}

	err = q.db.QueryRowContext(ctx, `
		INSERT INTO oauth2_uso_giornaliero (owner_type, owner_id, giorno, conteggio)
		VALUES ($1, $2, CURRENT_DATE, 1)
		ON CONFLICT (owner_type, owner_id, giorno)
		DO UPDATE SET conteggio = oauth2_uso_giornaliero.conteggio + 1
		RETURNING conteggio
	`, ownerType, ownerID).Scan(&conteggio)
	if err != nil {
		return false, nil, 0, fmt.Errorf("CheckAndIncrement upsert: %w", err)
	}

	if !limiteGiornaliero.Valid {
		return true, nil, conteggio, nil
	}
	lim := int(limiteGiornaliero.Int32)
	return conteggio <= lim, &lim, conteggio, nil
}

// Peek legge il limite del tier e il conteggio odierno SENZA incrementarlo
// (a differenza di CheckAndIncrement) — per mostrare la quota residua in
// una pagina (es. la dashboard) senza che la sola visualizzazione consumi
// quota.
func (q *QuotaChecker) Peek(ctx context.Context, ownerType, ownerID, tier string) (limite *int, conteggio int, err error) {
	var limiteGiornaliero sql.NullInt32
	err = q.db.QueryRowContext(ctx, `
		SELECT limite_giornaliero FROM oauth2_tiers WHERE nome = $1
	`, tier).Scan(&limiteGiornaliero)
	if err != nil {
		return nil, 0, fmt.Errorf("Peek tier: %w", err)
	}

	err = q.db.QueryRowContext(ctx, `
		SELECT conteggio FROM oauth2_uso_giornaliero
		WHERE owner_type = $1 AND owner_id = $2 AND giorno = CURRENT_DATE
	`, ownerType, ownerID).Scan(&conteggio)
	if err == sql.ErrNoRows {
		conteggio = 0
	} else if err != nil {
		return nil, 0, fmt.Errorf("Peek select: %w", err)
	}

	if !limiteGiornaliero.Valid {
		return nil, conteggio, nil
	}
	lim := int(limiteGiornaliero.Int32)
	return &lim, conteggio, nil
}
