package personaggi

import (
	"context"
	"testing"
)

// Attacchi, cure e azioni dei privilegi (2/12/2026): i casi del catalogo
// (Soffio del dragonide, Recuperare energie del guerriero, Scarica di
// adrenalina dell'orco) e un attacco con tiro per colpire, su un barbaro di
// 5º livello (Forza 15, Costituzione 13, bonus di competenza +3).
func TestTratti_AttacchiCureAzioni(t *testing.T) {
	c := catalogoDiProva()
	livelli := c["classe/barbaro"]["proprietà-di-classe"].([]interface{})
	primo := livelli[0].(m)
	primo["tratti-di-classe"] = append(append([]interface{}{}, primo["tratti-di-classe"].([]interface{})...),
		m{"nome": "Recuperare energie", "tipo-azione": "Azione Bonus",
			"cure": l(m{"tipo-elemento": "cura", "valore": m{"numero-di-dadi": 1.0, "tipo-di-dado": "d10", "moltiplicatore-livello": 1.0, "livello-riferimento": "classe"},
				"consumo-risorsa": m{"nome-risorsa": "Recuperare energie", "quantità": 1.0}}),
			"risorse": l(m{"nome": "Recuperare energie", "valore-massimo": 2.0, "reset-con-riposo-breve": true})},
		m{"nome": "Scarica di adrenalina", "tipo-azione": "Azione Bonus",
			"cure": l(m{"tipo-elemento": "cura", "valore": m{"bonus-competenza": true}, "punti-ferita-temporanei": true})},
		m{"nome": "Soffio", "tipo-azione": "Nessuna",
			"risorse": l(m{"id": "soffio-risorsa", "nome": "Soffio", "valore-massimo": 2.0, "reset-con-riposo-lungo": true}),
			"attacchi": l(m{"tipo-elemento": "attacco", "nome": "Soffio", "tipo": "Tiro Salvezza", "tipo-di-azione": "Azione",
				"forma-area-effetto": "cono", "dimensione-area-effetto": m{"valore": 4.5, "unità-di-misura": "m"},
				"consumo-risorsa": m{"id-risorsa": "soffio-risorsa", "quantità": 1.0},
				"effetto-attacco": m{"tiro-salvezza": "Destrezza", "cd-formula": m{"valore-fisso": 8.0, "caratteristica": "Costituzione", "bonus-competenza": true},
					"danni-al-successo": "Metà", "successo": m{"effetto": l()},
					"fallimento": m{"effetto": l(m{"tipo-di-danno": l(m{"categoria": "Danno", "tipo-di-danno": "Acido"}, m{"categoria": "Danno", "tipo-di-danno": "Fuoco"}),
						"numero-di-dadi": 1.0, "tipo-di-dado": "d10", "caratteristica-associata": "Nessuna",
						"scalatura": l(m{"livello": 5.0, "numero-di-dadi": 2.0}, m{"livello": 11.0, "numero-di-dadi": 3.0})})}}})},
		m{"nome": "Pugno di pietra", "tipo-azione": "Azione",
			"attacchi": l(m{"tipo-elemento": "attacco", "tipo": "Melee", "caratteristica-associata": "Automatica",
				"portata": m{"valore": 1.5, "unità-di-misura": "m"},
				"effetto-attacco": l(m{"tipo-di-danno": l(m{"categoria": "Danno", "tipo-di-danno": "Contundente"}),
					"numero-di-dadi": 1.0, "tipo-di-dado": "d6", "caratteristica-associata": "Automatica"})}),
			"azioni": l(m{"tipo-elemento": "azione", "nome": "Grido", "descrizione": "Spaventi i nemici vicini.",
				"tiro": m{"numero-dadi": 1.0, "tipo-di-dado": "d4"}, "consumo-risorsa": m{"nome-risorsa": "Ire", "quantità": 1.0}})})

	s, err := NewService(c).Calcola(context.Background(), personaggioDiProva())
	if err != nil {
		t.Fatal(err)
	}
	priv := map[string]PrivilegioScheda{}
	for _, p := range s.Privilegi {
		priv[p.Nome] = p
	}
	controlla := func(nome string, attesa AzionePrivilegio) {
		t.Helper()
		p := priv[nome]
		if len(p.Azioni) != 1 || p.Azioni[0] != attesa {
			t.Errorf("%s: %+v, attesa %+v", nome, p.Azioni, attesa)
		}
	}
	controlla("Recuperare energie", AzionePrivilegio{Nome: "Recuperare energie", TipoAzione: "Azione Bonus", Testo: "Recuperi 1d10 + 5 PF (1 Recuperare energie)."})
	controlla("Scarica di adrenalina", AzionePrivilegio{Nome: "Scarica di adrenalina", TipoAzione: "Azione Bonus", Testo: "Ottieni 3 PF temporanei."})
	controlla("Pugno di pietra", AzionePrivilegio{Nome: "Grido", TipoAzione: "Azione", Testo: "Spaventi i nemici vicini. Tiro: 1d4 (1 Ire)."})

	attacchi := map[string]AttaccoScheda{}
	for _, a := range s.Attacchi {
		attacchi[a.Nome] = a
	}
	soffio, ok := attacchi["Soffio"]
	if !ok || soffio.Tipo != "Privilegio" || soffio.TiroSalvezza == nil || soffio.TiroSalvezza.Caratteristica != "Destrezza" ||
		soffio.TiroSalvezza.ClasseDifficolta == nil || *soffio.TiroSalvezza.ClasseDifficolta != 12 || soffio.TiroSalvezza.AlSuccesso != "Metà" ||
		soffio.Danno != "2d10 Acido o Fuoco" || soffio.Gittata != "cono 4,5 m" || soffio.Uso != "1 Soffio" || soffio.Bonus != nil || soffio.Fonte != "Barbaro" {
		t.Errorf("Soffio: %+v (TS %+v)", soffio, soffio.TiroSalvezza)
	}
	pugno, ok := attacchi["Pugno di pietra"]
	if !ok || pugno.Bonus == nil || *pugno.Bonus != 5 || pugno.Danno != "1d6 + 2 Contundente" || pugno.Gittata != "portata 1,5 m" || pugno.TiroSalvezza != nil {
		t.Errorf("Pugno di pietra: %+v", pugno)
	}
}
