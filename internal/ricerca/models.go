package ricerca

// ContestoRicerca rappresenta il body della POST /ricerca
type ContestoRicerca struct {
	Tipi              []string       `json:"tipi"`
	// enum: CLASSI, SOTTOCLASSI, MOSTRI, INCANTESIMI, SPECIE,
	//       BACKGROUND, OGGETTI, TALENTI, MAESTRIE, REGOLE, CONDIZIONI
	Condizione        *string        `json:"condizione,omitempty"`
	// enum: "and", "or" — come combinare i perimetri
	PerimetroRicerca  []CampoRicerca `json:"perimetro-ricerca,omitempty"`
	CampiInRisposta   []string       `json:"campi-in-risposta,omitempty"`
	// "*" per tutti i campi
	OrdinaPerCampo    *string        `json:"ordina-per-campo,omitempty"`
	Sort              *string        `json:"sort,omitempty"`
	// enum: "asc", "desc"
	Limit             *int           `json:"$limit,omitempty"`
	// -1 = tutti i record
	Offset            *int           `json:"$offset,omitempty"`
}

// CampoRicerca è una coppia chiave/valore con supporto regex
type CampoRicerca struct {
	NomeAttributo string `json:"nome-attributo"`
	ParolaChiave  string `json:"parola-chiave"`
	// Supporta regex: ".*fuoco.*", "goblin.*", "Forza|Destrezza"
}

// Suggerimento è una voce della ricerca multi-dominio per nome (GET
// /ricerca/suggerimenti): solo tipo, id e nome, per proporre opzioni mentre
// si digita senza caricare l'entità completa.
type Suggerimento struct {
	Tipo TipoRicerca `json:"tipo"`
	ID   string      `json:"id"`
	Nome string      `json:"nome"`
	// solo per le sottoclassi: serve a costruire il percorso annidato
	// /classi/{id-classe}/sotto-classi/{id}
	IDClasseAssociata *string `json:"id-classe-associata,omitempty"`
}

// RispostaSuggerimenti è la risposta di GET /ricerca/suggerimenti.
type RispostaSuggerimenti struct {
	Query        string         `json:"query"`
	Suggerimenti []Suggerimento `json:"suggerimenti"`
}

// TabelleNome mappa ogni tipo alla tabella e alla colonna del nome usate per
// i suggerimenti (le condizioni non hanno una colonna "nome").
var TabelleNome = map[TipoRicerca]struct{ Tabella, Colonna string }{
	TipoClassi:      {"classi", "nome"},
	TipoSottoclassi: {"sottoclassi", "nome"},
	TipoMostri:      {"mostri", "nome"},
	TipoIncantesimi: {"incantesimi", "nome"},
	TipoSpecie:      {"specie", "nome"},
	TipoBackground:  {"background", "nome"},
	TipoOggetti:     {"oggetti", "nome"},
	TipoTalenti:     {"talenti", "nome"},
	TipoMaestrie:    {"maestrie", "nome"},
	TipoRegole:      {"regole", "nome"},
	TipoCondizioni:  {"condizioni", "tipo_di_condizione"},
	TipoLinguaggi:   {"linguaggi", "nome"},
}

// OrdineTipi è l'ordine stabile in cui i tipi vengono considerati quando
// non se ne specifica nessuno.
var OrdineTipi = []TipoRicerca{
	TipoClassi, TipoSottoclassi, TipoSpecie, TipoBackground, TipoTalenti,
	TipoIncantesimi, TipoMostri, TipoOggetti, TipoMaestrie, TipoCondizioni,
	TipoRegole, TipoLinguaggi,
}

// TipoRicerca è l'enum dei tipi ricercabili
type TipoRicerca string

const (
	TipoClassi      TipoRicerca = "CLASSI"
	TipoSottoclassi TipoRicerca = "SOTTOCLASSI"
	TipoMostri      TipoRicerca = "MOSTRI"
	TipoIncantesimi TipoRicerca = "INCANTESIMI"
	TipoSpecie      TipoRicerca = "SPECIE"
	TipoBackground  TipoRicerca = "BACKGROUND"
	TipoOggetti     TipoRicerca = "OGGETTI"
	TipoTalenti     TipoRicerca = "TALENTI"
	TipoMaestrie    TipoRicerca = "MAESTRIE"
	TipoRegole      TipoRicerca = "REGOLE"
	TipoCondizioni  TipoRicerca = "CONDIZIONI"
	TipoLinguaggi   TipoRicerca = "LINGUAGGI"
)

// TipiValidi lista tutti i tipi ammessi
var TipiValidi = map[TipoRicerca]bool{
	TipoClassi:      true,
	TipoSottoclassi: true,
	TipoMostri:      true,
	TipoIncantesimi: true,
	TipoSpecie:      true,
	TipoBackground:  true,
	TipoOggetti:     true,
	TipoTalenti:     true,
	TipoMaestrie:    true,
	TipoRegole:      true,
	TipoCondizioni:  true,
	TipoLinguaggi:   true,
}

// ColonneTipo mappa ogni tipo alle colonne ricercabili
// (usato per validare i nome-attributo nel perimetro di ricerca)
var ColonneTipo = map[TipoRicerca]map[string]string{
	TipoClassi:      {"nome": "cl.nome", "dado-vita": "cl.dado_vita", "doc-riferimento": "cl.doc_riferimento"},
	TipoSottoclassi: {"nome": "sc.nome", "doc-riferimento": "sc.doc_riferimento"},
	TipoMostri:      {"nome": "m.nome", "tipo-creatura": "m.tipo_creatura", "grado-sfida": "m.grado_sfida", "doc-riferimento": "m.doc_riferimento"},
	TipoIncantesimi: {"nome": "i.nome", "livello": "i.livello", "scuola-di-magia": "i.scuola_di_magia", "durata": "i.durata", "doc-riferimento": "i.doc_riferimento"},
	TipoSpecie:      {"nome": "s.nome", "taglia": "s.taglia", "tipo": "s.tipo", "doc-riferimento": "s.doc_riferimento"},
	TipoBackground:  {"nome": "b.nome", "doc-riferimento": "b.doc_riferimento"},
	TipoOggetti:     {"nome": "o.nome", "tipo-oggetto": "o.tipo_oggetto", "rarita": "o.rarita", "doc-riferimento": "o.doc_riferimento"},
	TipoTalenti:     {"nome": "t.nome", "categoria": "t.categoria", "doc-riferimento": "t.doc_riferimento"},
	TipoMaestrie:    {"nome": "ma.nome", "doc-riferimento": "ma.doc_riferimento"},
	TipoRegole:      {"nome": "r.nome", "doc-riferimento": "r.doc_riferimento"},
	TipoCondizioni:  {"nome": "c.tipo_di_condizione", "doc-riferimento": "c.doc_riferimento"},
	TipoLinguaggi:   {"nome": "l.nome", "doc-riferimento": "l.doc_riferimento"},
}