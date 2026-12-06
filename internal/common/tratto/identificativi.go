package tratto

import (
	"fmt"

	"quintaedizione.api/internal/common"
)

// Identificativi dei tratti dei contenuti creati dagli utenti (specie,
// lignaggi, talenti): l'archivio li ricava dai nomi, con l'id del contenuto
// davanti, così restano gli stessi quando il contenuto si aggiorna e non si
// confondono con quelli di altri contenuti. Lavorano sul documento già letto
// come mappe (json con UseNumber).

// AssegnaIdentificativi dà ai tratti l'id «<base>-tratto-<nome>» (con -2,
// -3 per i nomi ripetuti) e alle loro scelte «<id del tratto>-scelta-<n>», e
// scrive la sorgente: tipo e contenuto che li dà.
func AssegnaIdentificativi(base, idSorgente, tipoSorgente string, tratti interface{}) {
	usati := map[string]bool{}
	for _, t := range Voci(tratti) {
		nome, _ := t["nome"].(string)
		id := Unico(usati, fmt.Sprintf("%s-tratto-%s", base, Slug(nome)))
		t["id"] = id
		t["tipo-di-sorgente"] = tipoSorgente
		t["id-dettaglio-sorgente"] = idSorgente
		for n, s := range Voci(t["scelte"]) {
			s["id"] = fmt.Sprintf("%s-scelta-%d", id, n+1)
		}
	}
}

// Slug: il nome in forma di id ("senza-nome" se vuoto).
func Slug(nome string) string {
	if s := common.SlugNome(nome); s != "" {
		return s
	}
	return "senza-nome"
}

// Unico: lo stesso id per due nomi uguali riceve -2, -3...
func Unico(usati map[string]bool, id string) string {
	base := id
	for n := 2; usati[id]; n++ {
		id = fmt.Sprintf("%s-%d", base, n)
	}
	usati[id] = true
	return id
}

// Voci: gli oggetti di un elenco del documento.
func Voci(v interface{}) []map[string]interface{} {
	elenco, _ := v.([]interface{})
	out := make([]map[string]interface{}, 0, len(elenco))
	for _, e := range elenco {
		if voce, ok := e.(map[string]interface{}); ok {
			out = append(out, voce)
		}
	}
	return out
}
