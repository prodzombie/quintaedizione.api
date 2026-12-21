package mechanics

import "testing"

func TestEverySpellHasAnOutcome(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		for _, locale := range []string{"en", "it"} {
			for slug, record := range recordsBySlug(t, edition, locale, "Spells") {
				m := Project(edition, "spells", record)
				outcome := len(m.GetModifiers())+len(m.GetChoices())+len(m.GetActions())+len(m.GetGrants()) > 0
				for _, event := range m.GetEvents() {
					outcome = outcome || len(event.GetEffects()) > 0
				}
				if !outcome {
					t.Errorf("%s %s %s has no outcome", edition, locale, slug)
				}
			}
		}
	}
}
