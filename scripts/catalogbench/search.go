package main

import (
	"database/sql"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

const page = 20

type searchFunc func(string) []hit

func scan(docs []entry) searchFunc {
	names := make([]string, len(docs))
	bodies := make([]string, len(docs))
	for i, doc := range docs {
		names[i], bodies[i] = strings.ToLower(doc.name), strings.ToLower(doc.body)
	}
	return func(q string) []hit {
		var hits []hit
		for i, name := range names {
			if strings.Contains(name, q) {
				hits = append(hits, result(docs[i], q, true))
				if len(hits) == page {
					return hits
				}
			}
		}
		for i, body := range bodies {
			if strings.Contains(body, q) && !strings.Contains(names[i], q) {
				hits = append(hits, result(docs[i], q, false))
				if len(hits) == page {
					break
				}
			}
		}
		return hits
	}
}

func sqlite(path string, docs []entry) (*sql.DB, searchFunc) {
	db, err := sql.Open("sqlite3", path)
	check(err)
	_, err = db.Exec("CREATE VIRTUAL TABLE docs USING fts5(id UNINDEXED,name,body,tokenize='trigram')")
	check(err)
	tx, err := db.Begin()
	check(err)
	insert, err := tx.Prepare("INSERT INTO docs(id,name,body) VALUES(?,?,?)")
	check(err)
	for _, doc := range docs {
		_, err = insert.Exec(doc.id, doc.name, doc.body)
		check(err)
	}
	check(insert.Close())
	check(tx.Commit())
	nameQuery, err := db.Prepare("SELECT id,name FROM docs WHERE name MATCH ? ORDER BY rowid LIMIT ?")
	check(err)
	bodyQuery, err := db.Prepare("SELECT id,name,body FROM docs WHERE docs MATCH ? ORDER BY rowid LIMIT ?")
	check(err)
	return db, func(q string) []hit {
		phrase := `"` + strings.ReplaceAll(q, `"`, `""`) + `"`
		var hits []hit
		rows, err := nameQuery.Query(phrase, page)
		check(err)
		for rows.Next() {
			var h hit
			check(rows.Scan(&h.id, &h.name))
			hits = append(hits, h)
		}
		check(rows.Err())
		check(rows.Close())
		if len(hits) == page {
			return hits
		}
		rows, err = bodyQuery.Query("body : "+phrase+" NOT name : "+phrase, page-len(hits))
		check(err)
		for rows.Next() {
			var doc entry
			check(rows.Scan(&doc.id, &doc.name, &doc.body))
			hits = append(hits, result(doc, q, false))
		}
		check(rows.Err())
		check(rows.Close())
		return hits
	}
}
