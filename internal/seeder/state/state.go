package state

import (
    "context"
    "database/sql"
    "fmt"
    "time"
)

type Stato string

const (
    StatoPending    Stato = "pending"
    StatoInProgress Stato = "in_progress"
    StatoCompleted  Stato = "completed"
    StatoFailed     Stato = "failed"
)

type SeederState struct {
    ID               int64
    TipoEntita       string
    Fonte            string
    Stato            Stato
    PagineElaborate  int
    TotalePagine     int
    ElementiInseriti int
    Errore           *string
    AvviatoAlle      time.Time
    CompletatoAlle   *time.Time
}

// StateManager gestisce lo stato di avanzamento del seeder
type StateManager interface {
    // GetOrCreate restituisce lo stato esistente o ne crea uno nuovo
    GetOrCreate(ctx context.Context, tipo, fonte string) (*SeederState, error)
    // IsCompleted controlla se il tipo è già stato completato
    IsCompleted(ctx context.Context, tipo, fonte string) (bool, error)
    // MarkInProgress segna il tipo come in elaborazione
    MarkInProgress(ctx context.Context, tipo, fonte string, totalePagine int) error
    // UpdateProgress aggiorna il progresso
    UpdateProgress(ctx context.Context, tipo, fonte string, pagineElaborate, elementiInseriti int) error
    // MarkCompleted segna il tipo come completato
    MarkCompleted(ctx context.Context, tipo, fonte string, elementiInseriti int) error
    // MarkFailed segna il tipo come fallito
    MarkFailed(ctx context.Context, tipo, fonte string, errore string) error
    // Reset resetta lo stato di un tipo
    Reset(ctx context.Context, tipo, fonte string) error
}

type postgresStateManager struct {
    db *sql.DB
}

func NewPostgresStateManager(db *sql.DB) StateManager {
    return &postgresStateManager{db: db}
}

func (m *postgresStateManager) GetOrCreate(ctx context.Context, tipo, fonte string) (*SeederState, error) {
    var s SeederState
    var errore sql.NullString
    var completataAlle sql.NullTime

    err := m.db.QueryRowContext(ctx, `
        SELECT id, tipo_entita, fonte, stato, pagine_elaborate,
               totale_pagine, elementi_inseriti, errore, avviato_alle, completato_alle
        FROM seeder_state
        WHERE tipo_entita = $1 AND fonte = $2
        ORDER BY id DESC LIMIT 1
    `, tipo, fonte).Scan(
        &s.ID, &s.TipoEntita, &s.Fonte, &s.Stato,
        &s.PagineElaborate, &s.TotalePagine, &s.ElementiInseriti,
        &errore, &s.AvviatoAlle, &completataAlle,
    )

    if err == sql.ErrNoRows {
        // Crea nuovo stato
        err = m.db.QueryRowContext(ctx, `
            INSERT INTO seeder_state (tipo_entita, fonte, stato)
            VALUES ($1, $2, 'pending')
            RETURNING id, avviato_alle
        `, tipo, fonte).Scan(&s.ID, &s.AvviatoAlle)

        if err != nil {
            return nil, fmt.Errorf("GetOrCreate INSERT: %w", err)
        }

        s.TipoEntita = tipo
        s.Fonte = fonte
        s.Stato = StatoPending
        return &s, nil
    }

    if err != nil {
        return nil, fmt.Errorf("GetOrCreate SELECT: %w", err)
    }

    if errore.Valid {
        s.Errore = &errore.String
    }
    if completataAlle.Valid {
        s.CompletatoAlle = &completataAlle.Time
    }

    return &s, nil
}

func (m *postgresStateManager) IsCompleted(ctx context.Context, tipo, fonte string) (bool, error) {
    var count int
    err := m.db.QueryRowContext(ctx, `
        SELECT COUNT(*) FROM seeder_state
        WHERE tipo_entita = $1 AND fonte = $2 AND stato = 'completed'
    `, tipo, fonte).Scan(&count)
    if err != nil {
        return false, err
    }
    return count > 0, nil
}

func (m *postgresStateManager) MarkInProgress(ctx context.Context, tipo, fonte string, totalePagine int) error {
    _, err := m.db.ExecContext(ctx, `
        UPDATE seeder_state
        SET stato = 'in_progress', totale_pagine = $3, avviato_alle = CURRENT_TIMESTAMP
        WHERE tipo_entita = $1 AND fonte = $2
    `, tipo, fonte, totalePagine)
    return err
}

func (m *postgresStateManager) UpdateProgress(ctx context.Context, tipo, fonte string, pagineElaborate, elementiInseriti int) error {
    _, err := m.db.ExecContext(ctx, `
        UPDATE seeder_state
        SET pagine_elaborate = $3, elementi_inseriti = $4
        WHERE tipo_entita = $1 AND fonte = $2
    `, tipo, fonte, pagineElaborate, elementiInseriti)
    return err
}

func (m *postgresStateManager) MarkCompleted(ctx context.Context, tipo, fonte string, elementiInseriti int) error {
    _, err := m.db.ExecContext(ctx, `
        UPDATE seeder_state
        SET stato = 'completed', elementi_inseriti = $3, completato_alle = CURRENT_TIMESTAMP
        WHERE tipo_entita = $1 AND fonte = $2
    `, tipo, fonte, elementiInseriti)
    return err
}

func (m *postgresStateManager) MarkFailed(ctx context.Context, tipo, fonte string, errore string) error {
    _, err := m.db.ExecContext(ctx, `
        UPDATE seeder_state
        SET stato = 'failed', errore = $3, completato_alle = CURRENT_TIMESTAMP
        WHERE tipo_entita = $1 AND fonte = $2
    `, tipo, fonte, errore)
    return err
}

func (m *postgresStateManager) Reset(ctx context.Context, tipo, fonte string) error {
    _, err := m.db.ExecContext(ctx, `
        UPDATE seeder_state
        SET stato = 'pending', pagine_elaborate = 0,
            totale_pagine = 0, elementi_inseriti = 0,
            errore = NULL, completato_alle = NULL
        WHERE tipo_entita = $1 AND fonte = $2
    `, tipo, fonte)
    return err
}