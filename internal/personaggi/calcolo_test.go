package personaggi

import (
	"context"
	"strconv"
	"strings"
	"testing"
)

type catalogoFinto map[string]map[string]interface{}

func (c catalogoFinto) Leggi(_ context.Context, genere, id string) (map[string]interface{}, error) {
	return c[genere+"/"+id], nil
}

func l(voci ...interface{}) []interface{} { return voci }

type m = map[string]interface{}

func catalogoDiProva() catalogoFinto {
	livelli := []interface{}{}
	for livello := 1; livello <= 20; livello++ {
		riga := m{"livello-classe": float64(livello), "bonus-competenza": float64(2 + (livello-1)/4), "tratti-di-classe": l()}
		if livello == 1 {
			riga["tratti-di-classe"] = l(
				m{"nome": "Difesa senza armatura", "descrizione": "x", "condizione-applicazione": "se non indossa un'armatura",
					"effetti": l(m{"modificatori": l(m{"tipo-modificatore": "TipoModClasseArmaturaBase", "valore-base": 10.0, "caratteristiche": l("Destrezza", "Costituzione")})})},
				m{"nome": "Ira", "effetti": l(m{"condizione-applicazione": "mentre l'ira è in atto", "descrizione": "resistenza",
					"modificatori": l(m{"tipo-modificatore": "TipoModDifesa", "tipo": "Resistenza", "difesa": m{"tipo-di-danno": "Tagliente"}})}),
					"risorse": l(m{"nome": "Ire", "valore-massimo": 2.0, "reset-con-riposo-lungo": true})},
				m{"nome": "Solo testo", "descrizione": "niente di strutturato"})
		}
		// un valore della tabella ha una riga per livello, con il valore di quel
		// livello: un intero o un dado (esito 78)
		riga["valori-di-classe"] = l(m{"nome": "Danni dell'ira", "valore": float64(2 + livello/9)},
			m{"nome": "Dado di prova", "numero-dadi": 1.0, "tipo-dado": map[bool]string{true: "d6", false: "d8"}[livello < 5]})
		if livello == 5 {
			riga["tratti-di-classe"] = l(m{"nome": "Attacco extra", "effetti": l(m{"condizione-applicazione": "con l'azione di Attacco",
				"modificatori": l(m{"tipo-modificatore": "TipoModAttacchiExtra", "numero-attacchi": 2.0})})})
		}
		livelli = append(livelli, riga)
	}
	// un incantatore completo e uno a metà, con gli slot della classe sola
	incantatore := func(nome, dado, caratteristica, progressione string, slot func(livello int) []interface{}, extra m) m {
		righe := []interface{}{}
		for livello := 1; livello <= 20; livello++ {
			riga := m{"livello-classe": float64(livello), "bonus-competenza": float64(2 + (livello-1)/4), "tratti-di-classe": l(m{"nome": "Incantesimi", "descrizione": "x"}),
				"incantesimi-di-classe": m{"slot-incantesimi": slot(livello), "incantesimi-preparati": float64(livello + 3), "trucchetti-conosciuti": 3.0}}
			if livello == 5 && extra != nil {
				riga["tratti-di-classe"] = l(extra)
			}
			righe = append(righe, riga)
		}
		return m{"nome": nome, "dado-vita": dado, "proprietà-di-classe": righe, "caratteristica-da-incantatore": caratteristica,
			"progressione-incantesimi": progressione, "caratteristiche-primarie": m{"elenco": l(caratteristica)},
			"competenze":  m{"tiri-salvezza": l(caratteristica), "armi": "Armi semplici", "armature": "Nessuno", "abilità": m{"numero-scelte": 2.0}},
			"multiclasse": m{"testo": "Dado Vita.", "armature": l(), "armi-da-guerra": false}}
	}
	slotMago := func(livello int) []interface{} {
		return l(m{"numero-slot": float64(1 + livello), "livello-slot-incantesimo": 1.0}, m{"numero-slot": float64(livello / 3), "livello-slot-incantesimo": 2.0})
	}
	slotPaladino := func(livello int) []interface{} {
		return l(m{"numero-slot": 2.0, "livello-slot-incantesimo": 1.0})
	}
	paladino := incantatore("Paladino", "d10", "Carisma", "metà", slotPaladino,
		m{"nome": "Attacco extra", "effetti": l(m{"modificatori": l(m{"tipo-modificatore": "TipoModAttacchiExtra", "numero-attacchi": 2.0})})})
	paladino["multiclasse"] = m{"testo": "x", "armature": l("Leggera", "Media", "Scudo"), "armi-da-guerra": true, "abilità": m{"numero-scelte": 1.0, "dalla-lista-della-classe": true}}
	paladino["caratteristiche-primarie"] = m{"elenco": l("Forza", "Carisma"), "combinazione": "tutte"}
	righeTabella := []interface{}{}
	for livello := 1; livello <= 20; livello++ {
		righeTabella = append(righeTabella, m{"Livello": strconv.Itoa(livello), "1": "4", "2": strconv.Itoa(livello / 2), "3": "—"})
	}
	return catalogoFinto{
		"classe/mago":     incantatore("Mago", "d6", "Intelligenza", "completa", slotMago, nil),
		"classe/paladino": paladino,
		"regola/" + IDRegolaIncantatoreMulticlasse: m{"nome": "Incantatore multiclasse", "tabelle": l(righeTabella)},
		"incantesimo/dardo":                        m{"nome": "Dardo", "livello": 1.0, "classi": l("mago"), "componenti": l("V", "S")},
		"incantesimo/punizione":                    m{"nome": "Punizione", "livello": 1.0, "classi": l("paladino"), "componenti": l("V")},
		"classe/barbaro": m{"nome": "Barbaro", "dado-vita": "d12", "proprietà-di-classe": livelli,
			"multiclasse":              m{"testo": "x", "armature": l("Scudo"), "armi-da-guerra": true},
			"caratteristiche-primarie": m{"elenco": l("Forza")},
			"competenze": m{"tiri-salvezza": l("Forza", "Costituzione"), "armi": "Armi semplici e da guerra", "armature": "Armature leggere e medie; scudi",
				"abilità": m{"numero-scelte": 2.0}}},
		"oggetto/ascia": m{"nome": "Ascia bipenne", "proprieta": m{"arma": m{"categoria": "Marziale", "tipo": "Melee",
			"danno": l(m{"numero-dadi": 1.0, "tipo-dado": "d12", "tipo-danno": "Tagliente"}), "proprieta": l(m{"nome-proprieta": "Due Mani"})}}},
		"oggetto/scudo":   m{"nome": "Scudo", "proprieta": m{"armatura": m{"categoria": "Scudo", "classe-armatura": m{"valore": 2.0}}}},
		"oggetto/piastre": m{"nome": "Armatura a piastre", "proprieta": m{"armatura": m{"categoria": "Pesante", "classe-armatura": m{"valore": 18.0}}}},
	}
}

func personaggioDiProva() Personaggio {
	return Personaggio{Nome: "Prova", Classi: []ClassePersonaggio{{IDClasse: "barbaro", Livello: 5}},
		Punteggi:          Punteggi{Metodo: MetodoSerieStandard, Forza: 15, Destrezza: 14, Costituzione: 13, Intelligenza: 8, Saggezza: 12, Carisma: 10},
		CompetenzeAbilita: []string{"Atletica", "Percezione"}}
}

func TestModificatoreDi(t *testing.T) {
	for punteggio, atteso := range map[int]int{1: -5, 3: -4, 8: -1, 9: -1, 10: 0, 11: 0, 12: 1, 15: 2, 20: 5, 25: 7} {
		if v := modificatoreDi(punteggio); v != atteso {
			t.Errorf("modificatore di %d = %d, atteso %d", punteggio, v, atteso)
		}
	}
}

func TestValidaPunteggi(t *testing.T) {
	casi := []struct {
		p      Punteggi
		atteso string
	}{
		{Punteggi{MetodoSerieStandard, 8, 10, 12, 13, 14, 15}, ""},
		{Punteggi{MetodoSerieStandard, 15, 15, 13, 12, 10, 8}, "serie standard"},
		{Punteggi{MetodoAcquisto, 15, 15, 15, 8, 8, 8}, ""},
		{Punteggi{MetodoAcquisto, 15, 15, 15, 9, 8, 8}, "costa 28"},
		{Punteggi{MetodoAcquisto, 16, 8, 8, 8, 8, 8}, "tra 8 e 15"},
		{Punteggi{MetodoLibero, 18, 3, 10, 10, 10, 10}, ""},
		{Punteggi{MetodoLibero, 19, 10, 10, 10, 10, 10}, "tra 3 e 18"},
		{Punteggi{"a caso", 10, 10, 10, 10, 10, 10}, "il metodo è"},
	}
	for _, c := range casi {
		err := validaPunteggi(c.p)
		if (c.atteso == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), c.atteso)) {
			t.Errorf("%+v: %v, atteso %q", c.p, err, c.atteso)
		}
	}
}

func TestCompetenteArma(t *testing.T) {
	casi := []struct {
		frase, categoria string
		proprieta        []string
		competente, ok   bool
	}{
		{"Armi semplici", "Semplice", nil, true, true},
		{"Armi semplici", "Marziale", nil, false, true},
		{"Armi semplici e da guerra", "Marziale", nil, true, true},
		{"Armi semplici e armi da guerra con la proprietà accurata o leggera", "Marziale", []string{"Accurata"}, true, true},
		{"Armi semplici e armi da guerra con la proprietà accurata o leggera", "Marziale", []string{"Pesante"}, false, true},
		{"Armi semplici e armi da guerra con la proprietà leggera", "Marziale", []string{"Leggera", "Da Lancio"}, true, true},
		{"Nessuno", "Semplice", nil, false, true},
		{"Solo le armi del clan", "Marziale", nil, false, false},
	}
	for _, c := range casi {
		competente, ok := competenteArma(c.frase, c.categoria, c.proprieta)
		if competente != c.competente || ok != c.ok {
			t.Errorf("%q, %s %v: %v %v, attesi %v %v", c.frase, c.categoria, c.proprieta, competente, ok, c.competente, c.ok)
		}
	}
}

func TestCalcola(t *testing.T) {
	svc := NewService(catalogoDiProva())
	p := personaggioDiProva()
	p.Equipaggiamento = []OggettoPosseduto{{IDOggetto: "ascia", Equipaggiato: true}, {IDOggetto: "scudo", Equipaggiato: true}}
	s, err := svc.Calcola(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	// d12: 12 + 4 × 7 + Costituzione (+1) × 5
	if s.PuntiFerita.Massimi != 45 || s.PuntiFerita.DadiVita != "5d12" {
		t.Errorf("punti ferita: %+v", s.PuntiFerita)
	}
	// senza armatura 10 + Des 2 + Cos 1, più lo scudo
	if s.ClasseArmatura.Valore != 15 || !s.ClasseArmatura.Scudo {
		t.Errorf("classe armatura: %+v", s.ClasseArmatura)
	}
	if s.BonusCompetenza != 3 || s.AttacchiPerAzione != 2 || s.Iniziativa != 2 || s.PercezionePassiva != 14 {
		t.Errorf("bonus %d, attacchi %d, iniziativa %d, percezione passiva %d", s.BonusCompetenza, s.AttacchiPerAzione, s.Iniziativa, s.PercezionePassiva)
	}
	// l'arma impugnata e il colpo senz'armi, che c'è sempre (esito 88): 1 + Forza (+2)
	if len(s.Attacchi) != 2 || s.Attacchi[0].Bonus == nil || *s.Attacchi[0].Bonus != 5 || s.Attacchi[0].Danno != "1d12 +2 Tagliente" || !s.Attacchi[0].Competente ||
		s.Attacchi[1].Nome != "Colpo senz'armi" || s.Attacchi[1].Bonus == nil || *s.Attacchi[1].Bonus != 5 || s.Attacchi[1].Danno != "3 Contundente" {
		t.Errorf("attacchi: %+v", s.Attacchi)
	}
	if forza := s.Caratteristiche[0]; forza.TiroSalvezza != 5 || !forza.CompetenzaTiroSalvezza {
		t.Errorf("tiro salvezza su Forza: %+v", forza)
	}
	// la resistenza dell'ira vale solo durante l'ira: si legge, non entra tra le difese
	if len(s.Difese) != 0 || len(s.AltriEffetti) != 1 || !strings.Contains(s.AltriEffetti[0].Descrizione, "mentre l'ira è in atto") {
		t.Errorf("difese %v, altri effetti %+v", s.Difese, s.AltriEffetti)
	}
	// ogni privilegio dice da dove viene, con il livello di classe
	if o := s.Privilegi[3].Origine; s.Privilegi[3].Nome != "Attacco extra" || o.Tipo != "Classe" || o.ID != "barbaro" || o.Livello != 5 || o.Classe != "Barbaro" {
		t.Errorf("origine dell'ultimo privilegio: %+v", s.Privilegi[3])
	}
	if s.AltriEffetti[0].Origine.Tipo != "Classe" || s.AltriEffetti[0].Origine.Nome != "Barbaro" {
		t.Errorf("origine dell'effetto non sommato: %+v", s.AltriEffetti[0])
	}
	if s.Copertura.Privilegi != 4 || s.Copertura.PrivilegiSoloTesto != 1 || s.Copertura.ModificatoriApplicati != 2 || s.Copertura.ModificatoriSoloLetti != 1 {
		t.Errorf("copertura: %+v", s.Copertura)
	}
	// le Ire sono l'unica risorsa da spendere; i Danni dell'ira sono un valore
	if len(s.Risorse) != 1 || s.Risorse[0].Recupero != "riposo lungo" || s.Risorse[0].Origine != (Origine{Tipo: "Classe", ID: "barbaro", Nome: "Barbaro", Livello: 1, IDClasse: "barbaro", Classe: "Barbaro"}) {
		t.Errorf("risorse: %+v", s.Risorse)
	}
	// al 5º livello: Danni dell'ira 2, Dado di prova 1d8; vale la riga del livello raggiunto
	if len(s.Valori) != 2 || s.Valori[0].Nome != "Danni dell'ira" || s.Valori[0].Valore != "2" || s.Valori[1].Valore != "1d8" || s.Valori[0].Origine.Livello != 5 {
		t.Errorf("valori: %+v", s.Valori)
	}

	// con un'armatura la difesa senza armatura non vale, e manca la competenza
	p.Equipaggiamento = []OggettoPosseduto{{IDOggetto: "piastre", Equipaggiato: true}}
	if s, err = svc.Calcola(context.Background(), p); err != nil || s.ClasseArmatura.Valore != 18 || len(s.Avvisi) == 0 {
		t.Errorf("con le piastre: %v %+v %v", err, s.ClasseArmatura, s.Avvisi)
	}
	// errori nelle scelte
	p = personaggioDiProva()
	p.Classi[0].IDClasse = "nessuna"
	if _, err := svc.Calcola(context.Background(), p); err == nil || !strings.Contains(err.Error(), "non trovata") {
		t.Errorf("classe inesistente: %v", err)
	}
	p = personaggioDiProva()
	p.PuntiFerita = &PuntiFeritaScelta{Metodo: PuntiFeritaTirati}
	p.Classi[0].TiriDadoVita = []int{12, 1, 6, 6}
	if s, err = svc.Calcola(context.Background(), p); err != nil || s.PuntiFerita.Massimi != 12+25+5 {
		t.Errorf("punti ferita tirati: %v %+v", err, s.PuntiFerita)
	}
}

func avvisoCon(s Scheda, parte string) bool {
	for _, a := range s.Avvisi {
		if strings.Contains(a, parte) {
			return true
		}
	}
	return false
}

func TestCalcola_Multiclasse(t *testing.T) {
	svc := NewService(catalogoDiProva())
	// barbaro 5 / mago 3 / paladino 5: Forza 15, Destrezza 14, Costituzione 13, Intelligenza 8, Saggezza 12, Carisma 10
	p := personaggioDiProva()
	p.Classi = []ClassePersonaggio{{IDClasse: "barbaro", Livello: 5}, {IDClasse: "mago", Livello: 3, Incantesimi: []string{"dardo"}},
		{IDClasse: "paladino", Livello: 5, Incantesimi: []string{"punizione"}}}
	p.Equipaggiamento = []OggettoPosseduto{{IDOggetto: "ascia", Equipaggiato: true}}
	s, err := svc.Calcola(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if s.Livello != 13 || s.BonusCompetenza != 5 || len(s.Classi) != 3 || s.Classi[1].Nome != "Mago" {
		t.Errorf("livello %d, bonus %d, classi %+v", s.Livello, s.BonusCompetenza, s.Classi)
	}
	// il massimo del dado solo al primo livello: 12 + 4×7 (d12) + 3×4 (d6) + 5×6 (d10) + Costituzione +1 × 13
	if s.PuntiFerita.Massimi != 12+28+12+30+13 || s.PuntiFerita.DadiVita != "5d12 + 3d6 + 5d10" {
		t.Errorf("punti ferita: %+v", s.PuntiFerita)
	}
	// gli stessi dadi per tipo, con il dado del 1º livello (esito 85)
	if pf := s.PuntiFerita; pf.TipoDadoPrimoLivello != "d12" || len(pf.DadiVitaPerTipo) != 3 ||
		pf.DadiVitaPerTipo[0].TipoDiDado != "d12" || pf.DadiVitaPerTipo[0].NumeroDiDadi != 5 ||
		pf.DadiVitaPerTipo[1].TipoDiDado != "d6" || pf.DadiVitaPerTipo[1].NumeroDiDadi != 3 ||
		pf.DadiVitaPerTipo[2].TipoDiDado != "d10" || pf.DadiVitaPerTipo[2].NumeroDiDadi != 5 {
		t.Errorf("dadi vita per tipo: %+v (primo %s)", pf.DadiVitaPerTipo, pf.TipoDadoPrimoLivello)
	}
	// i tiri salvezza sono solo quelli della classe iniziale
	for _, car := range s.Caratteristiche {
		if attesa := car.Caratteristica == "Forza" || car.Caratteristica == "Costituzione"; car.CompetenzaTiroSalvezza != attesa {
			t.Errorf("competenza nel tiro salvezza su %s: %v", car.Caratteristica, car.CompetenzaTiroSalvezza)
		}
	}
	// Attacco extra da due classi non è cumulativo
	if s.AttacchiPerAzione != 2 || !avvisoCon(s, "Attacco extra viene da più classi") {
		t.Errorf("attacchi per azione %d, avvisi %v", s.AttacchiPerAzione, s.Avvisi)
	}
	// lo stesso privilegio in più classi resta in elenco, segnato
	segnati := 0
	for _, pr := range s.Privilegi {
		if pr.InPiuClassi {
			segnati++
			if pr.Nome != "Attacco extra" && pr.Nome != "Incantesimi" {
				t.Errorf("segnato come presente in più classi: %s", pr.Nome)
			}
		}
	}
	// due "Attacco extra", tre "Incantesimi" del mago e quattro del paladino (al 5º ha Attacco extra)
	if segnati != 2+3+4 || !avvisoCon(s, "Attacco extra viene da più classi") || avvisoCon(s, "privilegi dati da più classi") {
		t.Errorf("privilegi segnati %d, avvisi %v", segnati, s.Avvisi)
	}
	// prerequisiti: il mago vuole Intelligenza 13 (è 8), il paladino Forza e Carisma (Carisma è 10)
	if !avvisoCon(s, "la classe Mago richiede un punteggio di almeno 13 in Intelligenza") || !avvisoCon(s, "la classe Paladino richiede un punteggio di almeno 13 in Forza e Carisma") ||
		avvisoCon(s, "la classe Barbaro richiede") {
		t.Errorf("prerequisiti: %v", s.Avvisi)
	}
	// incantesimi: una sezione per classe, ognuna con la sua caratteristica; slot comuni dalla tabella
	inc := s.Incantesimi
	if inc == nil || len(inc.PerClasse) != 2 || inc.PerClasse[0].Classe.Nome != "Mago" || inc.PerClasse[1].Classe.Nome != "Paladino" {
		t.Fatalf("sezioni degli incantesimi: %+v", inc)
	}
	if inc.PerClasse[0].Caratteristica != "Intelligenza" || *inc.PerClasse[0].ClasseDifficolta != 8+5-1 || inc.PerClasse[1].Caratteristica != "Carisma" || *inc.PerClasse[1].ClasseDifficolta != 8+5+0 {
		t.Errorf("caratteristiche e CD per classe: %+v %+v", inc.PerClasse[0], inc.PerClasse[1])
	}
	if len(inc.PerClasse[0].Elenco) != 1 || inc.PerClasse[0].Elenco[0].Nome != "Dardo" || inc.PerClasse[1].Elenco[0].Nome != "Punizione" || inc.PerClasse[0].Preparati != 6 {
		t.Errorf("elenchi per classe: %+v", inc.PerClasse)
	}
	// mago 3 per intero + paladino 5 per metà arrotondata per eccesso = 6: riga 6 della tabella
	if inc.LivelloDaIncantatore != 6 || len(inc.Slot) != 2 || inc.Slot[0] != (SlotScheda{1, 4}) || inc.Slot[1] != (SlotScheda{2, 3}) {
		t.Errorf("slot comuni: livello %d, %+v", inc.LivelloDaIncantatore, inc.Slot)
	}
	// competenze: le armi da guerra arrivano anche dal multiclasse, le armature dalle classi successive
	if !strings.Contains(strings.Join(s.Competenze.Armature, " "), "Media") || !s.Attacchi[0].Competente {
		t.Errorf("competenze: %+v, attacco %+v", s.Competenze, s.Attacchi)
	}

	// un solo incantatore tra le classi: valgono i suoi slot, non la tabella
	p.Classi = []ClassePersonaggio{{IDClasse: "barbaro", Livello: 2}, {IDClasse: "mago", Livello: 3}}
	if s, err = svc.Calcola(context.Background(), p); err != nil || s.Incantesimi.LivelloDaIncantatore != 0 || len(s.Incantesimi.Slot) != 2 || s.Incantesimi.Slot[0].Numero != 4 {
		t.Errorf("un solo incantatore: %v %+v", err, s.Incantesimi)
	}
	// punti ferita tirati: la classe iniziale ha un tiro in meno
	p.PuntiFerita = &PuntiFeritaScelta{Metodo: PuntiFeritaTirati}
	p.Classi[0].TiriDadoVita, p.Classi[1].TiriDadoVita = []int{5}, []int{6, 1, 3}
	if s, err = svc.Calcola(context.Background(), p); err != nil || s.PuntiFerita.Massimi != 12+5+10+5 {
		t.Errorf("punti ferita tirati: %v %+v", err, s.PuntiFerita)
	}
	p.Classi[1].TiriDadoVita = []int{6, 1}
	if _, err = svc.Calcola(context.Background(), p); err == nil || !strings.Contains(err.Error(), "per Mago servono 3 tiri") {
		t.Errorf("tiri mancanti: %v", err)
	}
	// errori
	p = personaggioDiProva()
	p.Classi = []ClassePersonaggio{{IDClasse: "barbaro", Livello: 12}, {IDClasse: "mago", Livello: 9}}
	if _, err = svc.Calcola(context.Background(), p); err == nil || !strings.Contains(err.Error(), "tra 1 e 20, non 21") {
		t.Errorf("livello oltre 20: %v", err)
	}
	p.Classi = []ClassePersonaggio{{IDClasse: "barbaro", Livello: 2}, {IDClasse: "barbaro", Livello: 1}}
	if _, err = svc.Calcola(context.Background(), p); err == nil || !strings.Contains(err.Error(), "più di una volta") {
		t.Errorf("classe ripetuta: %v", err)
	}
}
