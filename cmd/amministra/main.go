// amministra: operazioni sul database di quintaedizione.api per la fase 6
// dello Studio (accesso con gli utenti), da lanciare a mano con le stesse
// variabili d'ambiente del server (DB_HOST, DB_PORT, DB_USER, DB_PASSWORD,
// DB_NAME, DB_SSLMODE). Prima di scrivere conviene un pg_dump.
//
//	go run ./cmd/amministra sql <file.sql>
//	    applica un file SQL (le migrazioni di db/migrations/aggiornamenti)
//	go run ./cmd/amministra prima-parte <client_id>
//	    dà al client lo scope prima-parte: può chiedere token per conto degli
//	    utenti (lo Studio)
//	go run ./cmd/amministra admin
//	    elenca gli utenti con lo scope admin
//	go run ./cmd/amministra trasferisci <client_id> <email> [--prova]
//	    passa all'utente (per email) i contenuti del client: contenuti_utente,
//	    archivio_documenti e archivio_immagini. Si può ripetere: sposta ciò che
//	    il client ha creato dopo. Con --prova dice cosa farebbe senza scrivere.
//	    Un documento dell'archivio con lo stesso strumento e id già presente
//	    nell'utente resta al client (e si elenca); un'immagine uguale c'è già.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/lib/pq"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		uso()
	}
	db, err := sql.Open("postgres", fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		env("DB_HOST", "localhost"), env("DB_PORT", "5432"), env("DB_USER", "postgres"), os.Getenv("DB_PASSWORD"),
		env("DB_NAME", "postgres"), env("DB_SSLMODE", "disable")))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("database non raggiungibile: %v", err)
	}
	ctx := context.Background()
	switch os.Args[1] {
	case "sql":
		if len(os.Args) != 3 {
			uso()
		}
		testo, err := os.ReadFile(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, string(testo)); err != nil {
			log.Fatalf("%s: %v", os.Args[2], err)
		}
		fmt.Printf("applicato %s\n", os.Args[2])
	case "prima-parte":
		if len(os.Args) != 3 {
			uso()
		}
		res, err := db.ExecContext(ctx, `UPDATE oauth2_clients SET scopes = array_append(scopes, 'prima-parte')
			WHERE id = $1 AND NOT ('prima-parte' = ANY(scopes))`, os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		n, _ := res.RowsAffected()
		var scopes []string
		if err := db.QueryRowContext(ctx, `SELECT scopes FROM oauth2_clients WHERE id = $1`, os.Args[2]).Scan(pq.Array(&scopes)); err != nil {
			log.Fatalf("client %s: %v", os.Args[2], err)
		}
		fmt.Printf("client %s: scope %s (%d riga cambiata)\n", os.Args[2], strings.Join(scopes, ", "), n)
	case "admin":
		rows, err := db.QueryContext(ctx, `SELECT id, email, nome, tier, attivo FROM utenti WHERE 'admin' = ANY(scopes) ORDER BY created_at`)
		if err != nil {
			log.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var id, email, nome, tier string
			var attivo bool
			rows.Scan(&id, &email, &nome, &tier, &attivo)
			fmt.Printf("%s  %s  %s  tier %s  attivo %v\n", id, email, nome, tier, attivo)
		}
	case "trasferisci":
		if len(os.Args) < 4 {
			uso()
		}
		prova := len(os.Args) > 4 && os.Args[4] == "--prova"
		if err := trasferisci(ctx, db, os.Args[2], os.Args[3], prova); err != nil {
			log.Fatal(err)
		}
	default:
		uso()
	}
}

func trasferisci(ctx context.Context, db *sql.DB, clientID, email string, prova bool) error {
	var utente string
	if err := db.QueryRowContext(ctx, `SELECT id FROM utenti WHERE lower(email) = lower($1)`, email).Scan(&utente); err != nil {
		return fmt.Errorf("utente %s: %w", email, err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	conta := func(q string) int {
		var n int
		if err := tx.QueryRowContext(ctx, q, clientID, utente).Scan(&n); err != nil {
			log.Fatalf("conteggio: %v", err)
		}
		return n
	}
	contenuti := conta(`SELECT count(*) FROM contenuti_utente WHERE owner_type = 'client' AND owner_id = $1 AND $2 <> ''`)
	documenti := conta(`SELECT count(*) FROM archivio_documenti d WHERE owner_type = 'client' AND owner_id = $1
		AND NOT EXISTS (SELECT 1 FROM archivio_documenti u WHERE u.owner_type = 'utente' AND u.owner_id = $2 AND u.strumento = d.strumento AND u.id = d.id)`)
	immagini := conta(`SELECT count(*) FROM archivio_immagini WHERE owner_type = 'client' AND owner_id = $1 AND $2 <> ''`)
	rows, err := tx.QueryContext(ctx, `SELECT d.strumento, d.id FROM archivio_documenti d WHERE owner_type = 'client' AND owner_id = $1
		AND EXISTS (SELECT 1 FROM archivio_documenti u WHERE u.owner_type = 'utente' AND u.owner_id = $2 AND u.strumento = d.strumento AND u.id = d.id)`, clientID, utente)
	if err != nil {
		return err
	}
	var doppi []string
	for rows.Next() {
		var s, id string
		rows.Scan(&s, &id)
		doppi = append(doppi, s+"/"+id)
	}
	rows.Close()
	fmt.Printf("dal client %s all'utente %s (%s): %d contenuti, %d documenti dell'archivio, %d immagini\n", clientID, email, utente, contenuti, documenti, immagini)
	if len(doppi) > 0 {
		fmt.Printf("restano al client (l'utente ha già un documento con lo stesso id): %s\n", strings.Join(doppi, ", "))
	}
	if prova {
		fmt.Println("prova: nulla è stato scritto")
		return nil
	}
	passi := []string{
		`UPDATE contenuti_utente SET owner_type = 'utente', owner_id = $2 WHERE owner_type = 'client' AND owner_id = $1`,
		`UPDATE archivio_documenti d SET owner_type = 'utente', owner_id = $2 WHERE owner_type = 'client' AND owner_id = $1
			AND NOT EXISTS (SELECT 1 FROM archivio_documenti u WHERE u.owner_type = 'utente' AND u.owner_id = $2 AND u.strumento = d.strumento AND u.id = d.id)`,
		// le immagini sono per impronta: se l'utente ha già la stessa, quella del client si toglie
		`INSERT INTO archivio_immagini (owner_type, owner_id, nome, tipo, dimensione, contenuto, creato_il)
			SELECT 'utente', $2, nome, tipo, dimensione, contenuto, creato_il FROM archivio_immagini WHERE owner_type = 'client' AND owner_id = $1
			ON CONFLICT DO NOTHING`,
		`DELETE FROM archivio_immagini WHERE owner_type = 'client' AND owner_id = $1 AND $2 <> ''`,
	}
	for _, q := range passi {
		if _, err := tx.ExecContext(ctx, q, clientID, utente); err != nil {
			return fmt.Errorf("trasferimento: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	fmt.Println("trasferimento fatto")
	return nil
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func uso() {
	log.Fatal(`uso: amministra sql <file> | prima-parte <client_id> | admin | trasferisci <client_id> <email> [--prova]`)
}
