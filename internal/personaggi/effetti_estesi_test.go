package personaggi

import (
	"context"
	"strings"
	"testing"
)

// Le sette proposte del 5/12/2026 nel calcolo della scheda, su un barbaro di
// 5º livello (bonus di competenza +3; «Danni dell'ira» 2, «Dado di prova» 1d8
// al 5º livello nel catalogo di prova).
func TestEffettiEstesi_BarbaroDi5(t *testing.T) {
	c := catalogoDiProva()
	livelli := c["classe/barbaro"]["proprietà-di-classe"].([]interface{})
	primo := livelli[0].(m)
	ca := func(n float64) m { return m{"tipo-modificatore": "TipoModClasseArmatura", "tipo-modifica": "somma", "valore": n} }
	primo["tratti-di-classe"] = append(append([]interface{}{}, primo["tratti-di-classe"].([]interface{})...),
		// 1. bersaglio: per gli alleati non conta; con sé stesso incluso sì
		m{"nome": "Scudo degli alleati", "effetti": l(
			m{"tipo-elemento": "effetto", "nome": "Protezione", "descrizione": "+2 alla CA degli alleati",
				"bersaglio": m{"tipo": "Alleato", "numero": 3.0, "visibile": true, "gittata": m{"valore": 9.0, "unità-di-misura": "m"}},
				"modificatori": l(ca(2))},
			m{"tipo-elemento": "effetto", "descrizione": "+1 alla CA tua e degli alleati vicini",
				"bersaglio": m{"tipo": "Alleato", "sé-incluso": true, "gittata": m{"valore": 3.0, "unità-di-misura": "m"}},
				"modificatori": l(ca(1))})},
		// 3-4. innesco a una soglia di punti ferita, e un effetto che ne attiva uno che non c'è
		m{"nome": "Furia della disperazione", "effetti": l(
			m{"tipo-elemento": "effetto", "nome": "Disperazione", "descrizione": "+1 ai tiri salvezza",
				"innesco": m{"evento": "Soglia di punti ferita", "soglia-percentuale": 50.0},
				"attiva":  l("Protezione", "Ruggito inesistente"),
				"modificatori": l(m{"tipo-modificatore": "TipoModTiro", "si-applica-a": l("tiro salvezza"), "caratteristica": "Tutte", "valore": m{"valore-fisso": 1.0}})})},
		// 5. iniziativa: bonus dal bonus di competenza; lo scambio non è un numero
		m{"nome": "Prontezza", "effetti": l(m{"tipo-elemento": "effetto", "descrizione": "iniziativa", "modificatori": l(
			m{"tipo-modificatore": "TipoModIniziativa", "iniziativa": 0.0, "valore": m{"bonus-competenza": true}},
			m{"tipo-modificatore": "TipoModIniziativa", "iniziativa": 0.0, "tipo-modifica": "scambio"})})},
		// 6. critico con 19-20 sui propri attacchi; quello «contro» si legge
		m{"nome": "Critico migliorato", "effetti": l(m{"tipo-elemento": "effetto", "descrizione": "critico", "modificatori": l(
			m{"tipo-modificatore": "TipoModCritico", "valore-minimo": 19.0, "si-applica-a": "Tutti"},
			m{"tipo-modificatore": "TipoModCritico", "valore-minimo": 18.0, "soggetto": "contro"})})},
		// 2. formula con le colonne della tabella della classe, e bersaglio di una cura
		m{"nome": "Respiro profondo", "tipo-azione": "Azione Bonus", "cure": l(
			m{"tipo-elemento": "cura", "valore": m{"valore-di-classe": "Dado di prova", "bonus-competenza": true}},
			m{"tipo-elemento": "cura", "nome": "Respiro condiviso", "valore": m{"valore-di-classe": "Danni dell'ira"},
				"bersaglio": m{"tipo": "Alleato", "gittata": m{"valore": 1.5, "unità-di-misura": "m"}}})})

	p := personaggioDiProva()
	s, err := NewService(c).Calcola(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	altri := []string{}
	for _, e := range s.AltriEffetti {
		altri = append(altri, e.Descrizione)
	}
	tutti := strings.Join(altri, " | ")
	// 1. bersaglio
	if !strings.Contains(tutti, "+2 alla CA degli alleati (fino a 3 alleati visibili entro 9 m)") {
		t.Errorf("effetto per gli alleati: %s", tutti)
	}
	base, _ := NewService(catalogoDiProva()).Calcola(context.Background(), personaggioDiProva())
	if s.ClasseArmatura.Valore != base.ClasseArmatura.Valore+1 {
		t.Errorf("CA %d, senza i tratti %d: deve contare solo il +1 che include sé stesso", s.ClasseArmatura.Valore, base.ClasseArmatura.Valore)
	}
	// 3-4. innesco e attivazioni
	if !strings.Contains(tutti, "+1 ai tiri salvezza (quando i punti ferita propri scendono al 50% o meno)") {
		t.Errorf("effetto con innesco: %s", tutti)
	}
	avvisi := strings.Join(s.Avvisi, " | ")
	if !strings.Contains(avvisi, "«Ruggito inesistente»") || strings.Contains(avvisi, "«Protezione»") {
		t.Errorf("avvisi sugli effetti attivati: %s", avvisi)
	}
	// 5. iniziativa: Destrezza +2 e bonus di competenza +3
	if s.Iniziativa != base.Iniziativa+3 {
		t.Errorf("iniziativa %d, senza i tratti %d", s.Iniziativa, base.Iniziativa)
	}
	// 6. critico negli attacchi con un tiro per colpire
	for _, a := range s.Attacchi {
		if a.Nome == "Colpo senz'armi" && a.Critico != 19 {
			t.Errorf("critico del colpo senz'armi: %+v", a)
		}
	}
	// 2. formule con le colonne della classe, bersaglio della cura
	var cure []AzionePrivilegio
	for _, pr := range s.Privilegi {
		if pr.Nome == "Respiro profondo" {
			cure = pr.Azioni
		}
	}
	if len(cure) != 2 || cure[0].Testo != "Recuperi 1d8 + 3 PF." || cure[1].Testo != "Recuperi 2 PF (bersaglio: un alleato entro 1,5 m)." {
		t.Errorf("cure con le colonne della classe: %+v", cure)
	}
}

// 7. Un privilegio che cambia come si lancia un incantesimo: Dardo come
// azione bonus e con la gittata doppia; una modifica che costa una risorsa
// (come la Metamagia) non cambia la scheda.
func TestEffettiEstesi_ModificaIncantesimo(t *testing.T) {
	c := catalogoDiProva()
	c["incantesimo/dardo"]["tempo-di-lancio"] = "1 azione"
	c["incantesimo/dardo"]["gittata"] = m{"distanza-massima": 36.0, "unità-di-misura": "m"}
	c["incantesimo/dardo"]["scuola-di-magia"] = "Invocazione"
	c["incantesimo/dardo"]["concentrazione"] = true
	livelli := c["classe/mago"]["proprietà-di-classe"].([]interface{})
	primo := livelli[0].(m)
	primo["tratti-di-classe"] = append(append([]interface{}{}, primo["tratti-di-classe"].([]interface{})...),
		m{"nome": "Lancio rapido", "effetti": l(m{"tipo-elemento": "effetto", "descrizione": "Dardo come azione bonus", "modificatori": l(
			m{"tipo-modificatore": "TipoModIncantesimo", "id-incantesimo": "dardo", "tempo-di-lancio": "1 azione bonus"},
			m{"tipo-modificatore": "TipoModIncantesimo", "scuole": l("Invocazione"), "livelli": l(1.0), "gittata-moltiplicatore": 2.0, "concentrazione": false})})},
		m{"nome": "Incantesimo silenzioso", "effetti": l(m{"tipo-elemento": "effetto", "descrizione": "senza componenti verbali",
			"consumo-risorsa": m{"nome-risorsa": "Punti stregoneria", "quantità": 1.0},
			"modificatori":    l(m{"tipo-modificatore": "TipoModIncantesimo", "componenti-tolte": l("V")})})})
	p := Personaggio{Nome: "Maga", Classi: []ClassePersonaggio{{IDClasse: "mago", Livello: 3, Incantesimi: []string{"dardo"}}},
		Punteggi: Punteggi{Metodo: MetodoSerieStandard, Forza: 8, Destrezza: 14, Costituzione: 13, Intelligenza: 15, Saggezza: 12, Carisma: 10}}
	s, err := NewService(c).Calcola(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if s.Incantesimi == nil || len(s.Incantesimi.PerClasse) == 0 {
		t.Fatalf("incantesimi: %+v", s.Incantesimi)
	}
	var dardo *IncantesimoScheda
	for i, v := range s.Incantesimi.PerClasse[0].Elenco {
		if v.ID == "dardo" {
			dardo = &s.Incantesimi.PerClasse[0].Elenco[i]
		}
	}
	if dardo == nil || dardo.TempoDiLancio != "1 azione bonus" || dardo.Gittata != "72 m" || dardo.Concentrazione || len(dardo.Modifiche) != 2 {
		t.Fatalf("Dardo modificato: %+v", dardo)
	}
	altri := ""
	for _, e := range s.AltriEffetti {
		altri += e.Descrizione + " | "
	}
	if !strings.Contains(altri, "senza componenti verbali (1 Punti stregoneria)") || strings.Contains(strings.Join(dardo.Modifiche, " "), "senza componenti") {
		t.Errorf("la modifica a pagamento si legge e non cambia l'incantesimo: %s / %v", altri, dardo.Modifiche)
	}
}
