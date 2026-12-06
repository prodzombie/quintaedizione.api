package personaggi

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

// Il ruolo del personaggio (giocatore o png) e le note del master per i png.
func TestRuoloPersonaggio(t *testing.T) {
	svc := NewService(catalogoDiProva())
	ctx := context.Background()

	s, err := svc.Calcola(ctx, personaggioDiProva())
	if err != nil || s.Ruolo != RuoloGiocatore {
		t.Fatalf("senza ruolo: %q, %v", s.Ruolo, err)
	}

	png := personaggioDiProva()
	png.Ruolo = RuoloPNG
	png.NotePNG = &NotePNG{RuoloNellaTrama: "oste della Volpe Zoppa", Atteggiamento: "indifferente", Luogo: "porto"}
	s, err = svc.Calcola(ctx, png)
	if err != nil || s.Ruolo != RuoloPNG {
		t.Fatalf("png: %q, %v", s.Ruolo, err)
	}
	// le regole del calcolo sono le stesse
	base, _ := svc.Calcola(ctx, personaggioDiProva())
	if !reflect.DeepEqual(s.PuntiFerita, base.PuntiFerita) || s.ClasseArmatura != base.ClasseArmatura {
		t.Errorf("un png si calcola diversamente: %+v contro %+v", s.PuntiFerita, base.PuntiFerita)
	}

	casi := map[string]struct {
		modifica func(*Personaggio)
		atteso   string
	}{
		"ruolo sconosciuto":     {func(p *Personaggio) { p.Ruolo = "mostro" }, `"mostro" non è un ruolo`},
		"note per un giocatore": {func(p *Personaggio) { p.NotePNG = &NotePNG{Luogo: "porto"} }, "valgono solo per un personaggio con ruolo png"},
		"atteggiamento sbagliato": {func(p *Personaggio) {
			p.Ruolo = RuoloPNG
			p.NotePNG = &NotePNG{Atteggiamento: "furioso"}
		}, `"furioso" non è un atteggiamento`},
	}
	for nome, c := range casi {
		p := personaggioDiProva()
		c.modifica(&p)
		if _, err := svc.Calcola(ctx, p); err == nil || !strings.Contains(err.Error(), c.atteso) {
			t.Errorf("%s: errore %v, atteso che contenga %q", nome, err, c.atteso)
		}
	}
}
