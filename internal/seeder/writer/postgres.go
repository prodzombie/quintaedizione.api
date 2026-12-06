package writer

import (
    "context"
    "database/sql"
    "encoding/json"
    "fmt"

    "quintaedizione.api/internal/seeder/parser"
)

// Writer scrive le entità parsate nel DB
type Writer interface {
    Write(ctx context.Context, entity parser.ParsedEntity) error
    // WriteAll scrive un batch di entità nella stessa transazione
    WriteAll(ctx context.Context, entities []parser.ParsedEntity) (int, error)
}

type postgresWriter struct {
    db *sql.DB
}

func NewPostgresWriter(db *sql.DB) Writer {
    return &postgresWriter{db: db}
}

func (w *postgresWriter) WriteAll(ctx context.Context, entities []parser.ParsedEntity) (int, error) {
    inserted := 0
    for _, entity := range entities {
        if err := w.Write(ctx, entity); err != nil {
            // Log l'errore e continua (non interrompere per un singolo elemento)
            fmt.Printf("WARN: errore scrittura %s [%s]: %v\n", entity.Tipo, entity.ID, err)
            continue
        }
        inserted++
    }
    return inserted, nil
}

func (w *postgresWriter) Write(ctx context.Context, entity parser.ParsedEntity) error {
    // ✅ Validazione minima pre-write
	if err := validaPreWrite(entity); err != nil {
		return fmt.Errorf("Write validazione [%s/%s]: %w",
			entity.Tipo, entity.ID, err)
	}
	
	switch entity.Tipo {
    case "incantesimi":
        return w.writeIncantesimo(ctx, entity.Dati)
    case "mostri":
        return w.writeMostro(ctx, entity.Dati)
    case "specie":
        return w.writeSpecie(ctx, entity.Dati)
    case "classi":
        return w.writeClasse(ctx, entity.Dati)
    case "background":
        return w.writeBackground(ctx, entity.Dati)
    case "talenti":
        return w.writeTalento(ctx, entity.Dati)
    case "condizioni":
        return w.writeCondizione(ctx, entity.Dati)
    case "maestrie":
        return w.writeMaestria(ctx, entity.Dati)
    case "oggetti":
        return w.writeOggetto(ctx, entity.Dati)
    case "regole":
        return w.writeRegola(ctx, entity.Dati)
    default:
        return fmt.Errorf("tipo non supportato: %s", entity.Tipo)
    }
}

// Ogni write usa INSERT ... ON CONFLICT DO NOTHING per idempotenza
func (w *postgresWriter) writeIncantesimo(ctx context.Context, dati map[string]interface{}) error {
    tx, err := w.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()

    id := getString(dati, "id")
    if id == "" {
        return fmt.Errorf("incantesimo senza id")
    }

    // Incantesimi tabella principale
    _, err = tx.ExecContext(ctx, `
        INSERT INTO incantesimi (
            id, nome, livello, scuola_di_magia, tempo_di_lancio,
            concentrazione, sempre_preparato, rituale,
            durata, descrizione, componenti_materiali, doc_riferimento,
            gittata_tipo, gittata_min, gittata_max, gittata_unita,
            area_valore, area_unita, bersaglio, tipo_area, effetto_incantesimo
        ) VALUES (
            $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12,
            $13, $14, $15, $16, $17, $18, $19, $20, $21
        )
        ON CONFLICT (id) DO NOTHING
    `,
        id,
        getString(dati, "nome"),
        getInt(dati, "livello"),
        getString(dati, "scuola-di-magia"),
        getString(dati, "tempo-di-lancio"),
        getBool(dati, "concentrazione"),
        getBool(dati, "sempre-preparato"),
        getBool(dati, "rituale"),
        getString(dati, "durata"),
        getString(dati, "descrizione"),
        getStringPtr(dati, "componenti-materiali"),
        getStringDefault(dati, "documentazione-di-riferimento", "DND 2024"),
        extractGittaraTipo(dati),
        extractGittataMin(dati),
        extractGittataMax(dati),
        extractGittataUnita(dati),
        extractAreaValore(dati),
        extractAreaUnita(dati),
        getStringPtr(dati, "bersaglio"),
        getStringPtr(dati, "tipo-area"),
        marshalJSON(dati["effetto-incantesimo"]),
    )
    if err != nil {
        return fmt.Errorf("writeIncantesimo INSERT: %w", err)
    }

    // Componenti
    if comps, ok := dati["componenti"].([]interface{}); ok {
        for _, c := range comps {
            if comp, ok := c.(string); ok {
                _, err = tx.ExecContext(ctx, `
                    INSERT INTO incantesimi_componenti (id_incantesimo, componente)
                    VALUES ($1, $2)
                    ON CONFLICT DO NOTHING
                `, id, comp)
                if err != nil {
                    return fmt.Errorf("writeIncantesimo componenti: %w", err)
                }
            }
        }
    }

    // Classi
    if classi, ok := dati["classi"].([]interface{}); ok {
        for _, cl := range classi {
            if classe, ok := cl.(string); ok {
                _, err = tx.ExecContext(ctx, `
                    INSERT INTO incantesimi_classi (id_incantesimo, id_classe)
                    VALUES ($1, $2)
                    ON CONFLICT DO NOTHING
                `, id, classe)
                if err != nil {
                    return fmt.Errorf("writeIncantesimo classi: %w", err)
                }
            }
        }
    }

    return tx.Commit()
}

func (w *postgresWriter) writeMostro(ctx context.Context, dati map[string]interface{}) error {
    id := getString(dati, "id")
    if id == "" {
        return fmt.Errorf("mostro senza id")
    }

    tx, err := w.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()

    _, err = tx.ExecContext(ctx, `
        INSERT INTO mostri (
            id, nome, descrizione, doc_riferimento,
            taglia, allineamento, tipo_creatura, sotto_tipo,
            classe_armatura, modificatore_iniziativa,
            grado_sfida, bonus_competenza
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
        ON CONFLICT (id) DO NOTHING
    `,
        id,
        getString(dati, "nome"),
        getStringPtr(dati, "descrizione"),
        getStringDefault(dati, "documentazione-di-riferimento", "DND 2024"),
        getString(dati, "taglia"),
        getStringPtr(dati, "allineamento"),
        getString(dati, "tipo-creatura"),
        getStringPtr(dati, "sotto-tipo"),
        getInt(dati, "classe-armatura"),
        getInt(dati, "modificatore-iniziativa"),
        getInt(dati, "grado-sfida"),
        getInt(dati, "bonus-competenza"),
    )
    if err != nil {
        return fmt.Errorf("writeMostro: %w", err)
    }

    // Velocità
    if velocita, ok := dati["velocità"].([]interface{}); ok {
        for _, v := range velocita {
            if vm, ok := v.(map[string]interface{}); ok {
                tx.ExecContext(ctx, `
                    INSERT INTO mostri_velocita (id_mostro, tipo, valore, unita_di_misura)
                    VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING
                `, id, getString(vm, "tipo"), getInt(vm, "valore"), getStringDefault(vm, "unità-di-misura", "m"))
            }
        }
    }

    // Caratteristiche
    if cars, ok := dati["caratteristiche"].([]interface{}); ok {
        for _, c := range cars {
            if cm, ok := c.(map[string]interface{}); ok {
                tx.ExecContext(ctx, `
                    INSERT INTO mostri_caratteristiche (id_mostro, caratteristica, valore, modificatore, tiro_salvezza)
                    VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING
                `, id,
                    getString(cm, "caratteristica"),
                    getInt(cm, "valore"),
                    getInt(cm, "modificatore"),
                    getIntPtr(cm, "tiro-salvezza"),
                )
            }
        }
    }

    // PuntiEsperienza
    if pes, ok := dati["punti-esperienza"].([]interface{}); ok {
        for _, pe := range pes {
            if pem, ok := pe.(map[string]interface{}); ok {
                tx.ExecContext(ctx, `
                    INSERT INTO mostri_punti_esperienza (id_mostro, valore, situazione)
                    VALUES ($1, $2, $3) ON CONFLICT DO NOTHING
                `, id, getInt(pem, "valore"), getStringPtr(pem, "situazione"))
            }
        }
    }

    return tx.Commit()
}

func (w *postgresWriter) writeCondizione(ctx context.Context, dati map[string]interface{}) error {
    id := getString(dati, "id")
    if id == "" {
        return fmt.Errorf("condizione senza id")
    }

    nome, _ := dati["nome"].(map[string]interface{})
    categoria := "Condizione"
    tipoDiCondizione := id
    if nome != nil {
        categoria = getStringDefault(nome, "categoria", "Condizione")
        tipoDiCondizione = getString(nome, "tipo-di-condizione")
    }

    _, err := w.db.ExecContext(ctx, `
        INSERT INTO condizioni (id, categoria, tipo_di_condizione, descrizione, doc_riferimento, effetto)
        VALUES ($1, $2, $3, $4, $5, $6)
        ON CONFLICT (id) DO NOTHING
    `,
        id, categoria, tipoDiCondizione,
        getString(dati, "descrizione"),
        getStringDefault(dati, "documentazione-di-riferimento", "DND 2024"),
        marshalJSON(dati["effetto"]),
    )
    return err
}

func (w *postgresWriter) writeSpecie(ctx context.Context, dati map[string]interface{}) error {
    id := getString(dati, "id")
    if id == "" {
        return fmt.Errorf("specie senza id")
    }

    tx, err := w.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()

    _, err = tx.ExecContext(ctx, `
        INSERT INTO specie (id, nome, tipo, taglia, dettaglio_taglia, descrizione, doc_riferimento)
        VALUES ($1,$2,$3,$4,$5,$6,$7)
        ON CONFLICT (id) DO NOTHING
    `,
        id, getString(dati, "nome"), getString(dati, "tipo"),
        getString(dati, "taglia"), getStringPtr(dati, "dettaglio-taglia"),
        getStringPtr(dati, "descrizione"),
        getStringDefault(dati, "documentazione-di-riferimento", "DND 2024"),
    )
    if err != nil {
        return err
    }

    // Velocità
    if velocita, ok := dati["velocità"].([]interface{}); ok {
        for _, v := range velocita {
            if vm, ok := v.(map[string]interface{}); ok {
                tx.ExecContext(ctx, `
                    INSERT INTO specie_velocita (id_specie, tipo, valore, unita_di_misura)
                    VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING
                `, id, getString(vm, "tipo"), getInt(vm, "valore"), getStringDefault(vm, "unità-di-misura", "m"))
            }
        }
    }

    // Lingue
    if lingue, ok := dati["lingua"].([]interface{}); ok {
        for _, l := range lingue {
            if lm, ok := l.(map[string]interface{}); ok {
                tx.ExecContext(ctx, `
                    INSERT INTO specie_lingue (id_specie, id_lingua)
                    VALUES ($1,$2) ON CONFLICT DO NOTHING
                `, id, getString(lm, "id-lingua"))
            }
        }
    }

    return tx.Commit()
}

func (w *postgresWriter) writeClasse(ctx context.Context, dati map[string]interface{}) error {
    id := getString(dati, "id")
    if id == "" {
        return fmt.Errorf("classe senza id")
    }
    _, err := w.db.ExecContext(ctx, `
        INSERT INTO classi (id, nome, descrizione, doc_riferimento, dado_vita)
        VALUES ($1,$2,$3,$4,$5)
        ON CONFLICT (id) DO NOTHING
    `,
        id, getString(dati, "nome"), getStringPtr(dati, "descrizione"),
        getStringDefault(dati, "documentazione-di-riferimento", "DND 2024"),
        getString(dati, "dado-vita"),
    )
    return err
}

func (w *postgresWriter) writeBackground(ctx context.Context, dati map[string]interface{}) error {
    id := getString(dati, "id")
    if id == "" {
        return fmt.Errorf("background senza id")
    }

    tx, err := w.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()

    _, err = tx.ExecContext(ctx, `
        INSERT INTO background (id, nome, doc_riferimento)
        VALUES ($1,$2,$3) ON CONFLICT (id) DO NOTHING
    `, id, getString(dati, "nome"), getStringDefault(dati, "documentazione-di-riferimento", "DND 2024"))
    if err != nil {
        return err
    }

    if cars, ok := dati["caratteristiche-associate"].([]interface{}); ok {
        for _, c := range cars {
            if cs, ok := c.(string); ok {
                tx.ExecContext(ctx, `
                    INSERT INTO background_caratteristiche (id_background, caratteristica)
                    VALUES ($1,$2) ON CONFLICT DO NOTHING
                `, id, cs)
            }
        }
    }

    if abil, ok := dati["competenza-abilità"].([]interface{}); ok {
        for _, a := range abil {
            if as, ok := a.(string); ok {
                tx.ExecContext(ctx, `
                    INSERT INTO background_competenze_abilita (id_background, abilita)
                    VALUES ($1,$2) ON CONFLICT DO NOTHING
                `, id, as)
            }
        }
    }

    return tx.Commit()
}

func (w *postgresWriter) writeTalento(ctx context.Context, dati map[string]interface{}) error {
    id := getString(dati, "id")
    if id == "" {
        return fmt.Errorf("talento senza id")
    }
    _, err := w.db.ExecContext(ctx, `
        INSERT INTO talenti (id, nome, descrizione, doc_riferimento, categoria, sotto_categoria, ripetibile, prerequisiti)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
        ON CONFLICT (id) DO NOTHING
    `,
        id, getString(dati, "nome"), getString(dati, "descrizione"),
        getStringDefault(dati, "documentazione-di-riferimento", "DND 2024"),
        getStringDefault(dati, "categoria", "Generale"),
        getStringPtr(dati, "sotto-categoria"),
        getBool(dati, "ripetibile"),
        marshalJSON(dati["prerequisiti"]),
    )
    return err
}

func (w *postgresWriter) writeMaestria(ctx context.Context, dati map[string]interface{}) error {
    id := getString(dati, "id")
    if id == "" {
        return fmt.Errorf("maestria senza id")
    }
    _, err := w.db.ExecContext(ctx, `
        INSERT INTO maestrie (id, nome, descrizione, doc_riferimento, effetto)
        VALUES ($1,$2,$3,$4,$5)
        ON CONFLICT (id) DO NOTHING
    `,
        id, getString(dati, "nome"), getString(dati, "descrizione"),
        getStringDefault(dati, "documentazione-di-riferimento", "DND 2024"),
        marshalJSON(dati["effetto"]),
    )
    return err
}

func (w *postgresWriter) writeOggetto(ctx context.Context, dati map[string]interface{}) error {
    id := getString(dati, "id")
    if id == "" {
        return fmt.Errorf("oggetto senza id")
    }
    _, err := w.db.ExecContext(ctx, `
        INSERT INTO oggetti (id, nome, tipo_oggetto, descrizione, quantita, rarita, doc_riferimento)
        VALUES ($1,$2,$3,$4,$5,$6,$7)
        ON CONFLICT (id) DO NOTHING
    `,
        id, getString(dati, "nome"),
        getStringDefault(dati, "tipo-oggetto", "AttrezzaturaAvventuriero"),
        getStringPtr(dati, "descrizione"),
        getIntDefault(dati, "quantita", 1),
        getStringDefault(dati, "rarita", "Comune"),
        getStringDefault(dati, "documentazione-di-riferimento", "DND 2024"),
    )
    return err
}

func (w *postgresWriter) writeRegola(ctx context.Context, dati map[string]interface{}) error {
    id := getString(dati, "id")
    if id == "" {
        return fmt.Errorf("regola senza id")
    }
    _, err := w.db.ExecContext(ctx, `
        INSERT INTO regole (id, nome, descrizione, doc_riferimento)
        VALUES ($1,$2,$3,$4)
        ON CONFLICT (id) DO NOTHING
    `,
        id, getString(dati, "nome"), getString(dati, "descrizione"),
        getStringDefault(dati, "documentazione-di-riferimento", "DND 2024"),
    )
    return err
}

// ---------------------------------------------------------------------------
// Helper per estrazione valori dalla map
// ---------------------------------------------------------------------------

func getString(m map[string]interface{}, key string) string {
    if v, ok := m[key].(string); ok {
        return v
    }
    return ""
}

func getStringDefault(m map[string]interface{}, key, def string) string {
    if v, ok := m[key].(string); ok && v != "" {
        return v
    }
    return def
}

func getStringPtr(m map[string]interface{}, key string) *string {
    if v, ok := m[key].(string); ok && v != "" {
        return &v
    }
    return nil
}

func getInt(m map[string]interface{}, key string) int {
    switch v := m[key].(type) {
    case int:
        return v
    case int64:
        return int(v)
    case float64:
        return int(v)
    }
    return 0
}

func getIntDefault(m map[string]interface{}, key string, def int) int {
    if v := getInt(m, key); v != 0 {
        return v
    }
    return def
}

func getIntPtr(m map[string]interface{}, key string) *int {
    switch v := m[key].(type) {
    case int:
        return &v
    case int64:
        i := int(v)
        return &i
    case float64:
        i := int(v)
        return &i
    }
    return nil
}

func getBool(m map[string]interface{}, key string) bool {
    if v, ok := m[key].(bool); ok {
        return v
    }
    return false
}

func marshalJSON(v interface{}) []byte {
    if v == nil {
        return []byte("[]")
    }
    data, err := json.Marshal(v)
    if err != nil {
        return []byte("[]")
    }
    return data
}

func extractGittaraTipo(dati map[string]interface{}) string {
    if g, ok := dati["gittata"].(map[string]interface{}); ok {
        if _, ok := g["distanza"]; ok {
            return "ravvicinata"
        }
    }
    return "normale"
}

func extractGittataMin(dati map[string]interface{}) *int {
    if g, ok := dati["gittata"].(map[string]interface{}); ok {
        return getIntPtr(g, "distanza-minima")
    }
    return nil
}

func extractGittataMax(dati map[string]interface{}) *int {
    if g, ok := dati["gittata"].(map[string]interface{}); ok {
        return getIntPtr(g, "distanza-massima")
    }
    return nil
}

func extractGittataUnita(dati map[string]interface{}) string {
    if g, ok := dati["gittata"].(map[string]interface{}); ok {
        return getStringDefault(g, "unità-di-misura", "m")
    }
    return "m"
}

func extractAreaValore(dati map[string]interface{}) *int {
    if a, ok := dati["area"].(map[string]interface{}); ok {
        return getIntPtr(a, "valore")
    }
    return nil
}

func extractAreaUnita(dati map[string]interface{}) *string {
    if a, ok := dati["area"].(map[string]interface{}); ok {
        s := getStringDefault(a, "unità-di-misura", "m")
        return &s
    }
    return nil
}

// validaPreWrite è l'ultimo controllo prima della scrittura
// verifica che i campi strettamente necessari per il DB siano presenti
func validaPreWrite(entity parser.ParsedEntity) error {
	if entity.ID == "" {
		return fmt.Errorf("id mancante")
	}

	nome, _ := entity.Dati["nome"].(string)
	if nome == "" {
		// Eccezione: le condizioni usano tipo-di-condizione come nome
		if entity.Tipo != "condizioni" {
			return fmt.Errorf("nome mancante")
		}
	}

	// Validazioni specifiche per tipo
	switch entity.Tipo {
	case "incantesimi":
		if _, ok := entity.Dati["livello"]; !ok {
			return fmt.Errorf("livello mancante")
		}
		if _, ok := entity.Dati["scuola-di-magia"]; !ok {
			return fmt.Errorf("scuola-di-magia mancante")
		}
	case "mostri":
		if _, ok := entity.Dati["tipo-creatura"]; !ok {
			return fmt.Errorf("tipo-creatura mancante")
		}
		if _, ok := entity.Dati["taglia"]; !ok {
			return fmt.Errorf("taglia mancante")
		}
	case "classi":
		if _, ok := entity.Dati["dado-vita"]; !ok {
			return fmt.Errorf("dado-vita mancante")
		}
	}

	return nil
}