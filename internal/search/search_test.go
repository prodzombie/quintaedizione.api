package search

import (
	"fmt"
	"strings"
	"testing"
)

func TestFindFragmentInsideSpellName(t *testing.T) {
	search := New([]Entry{{Type: "spell", ID: "palla-di-fuoco", Name: "Palla di fuoco", Language: "en"}}, "en")

	got := search.Find("uoc")
	if len(got) != 1 || got[0].Name != "Palla di fuoco" {
		t.Fatalf("Find(uoc) = %#v, want Palla di fuoco", got)
	}
}

func TestFindFragmentInsideDescription(t *testing.T) {
	search := New([]Entry{{Type: "monster", ID: "fire-elemental", Name: "Elemental", Description: "It is wreathed in fuoco.", Language: "en"}}, "en")

	got := search.Find("uoc")
	if len(got) != 1 || got[0].ID != "fire-elemental" {
		t.Fatalf("Find(uoc) = %#v, want fire-elemental", got)
	}
}

func TestRankNameMatchesBeforeDescriptionMatches(t *testing.T) {
	search := New([]Entry{
		{Type: "monster", ID: "fire-elemental", Name: "Elemental", Description: "It is wreathed in fuoco.", Language: "en"},
		{Type: "spell", ID: "palla-di-fuoco", Name: "Palla di fuoco", Language: "en"},
	}, "en")

	got := search.Find("uoc")
	if len(got) != 2 || got[0].ID != "palla-di-fuoco" || got[1].ID != "fire-elemental" {
		t.Fatalf("Find(uoc) identities = %#v, want spell then monster", got)
	}
}

func TestEntryMatchingNameAndDescriptionAppearsOnce(t *testing.T) {
	search := New([]Entry{{Type: "spell", ID: "palla-di-fuoco", Name: "Palla di fuoco", Description: "A burst of fuoco.", Language: "en"}}, "en")

	got := search.Find("uoc")
	if len(got) != 1 || got[0].ID != "palla-di-fuoco" {
		t.Fatalf("Find(uoc) = %#v, want the spell exactly once", got)
	}
}

func TestDescriptionMatchIncludesHighlightedExcerpt(t *testing.T) {
	description := "È una creatura antica. " + strings.Repeat("La sua armatura è resistente. ", 8) + "Il suo corpo è fatto di fuoco e luce. " + strings.Repeat("Cammina lentamente. ", 8)
	search := New([]Entry{{Type: "monster", ID: "fire-elemental", Name: "Elemental", Description: description, Language: "en"}}, "en")

	got := search.Find("uoc")
	if len(got) != 1 {
		t.Fatalf("Find(uoc) returned %d results, want 1", len(got))
	}
	var excerpt strings.Builder
	var highlighted []string
	for _, segment := range got[0].Excerpt {
		excerpt.WriteString(segment.Text)
		if segment.Match {
			highlighted = append(highlighted, segment.Text)
		}
	}
	if !strings.Contains(description, excerpt.String()) || len([]rune(excerpt.String())) > 80 {
		t.Fatalf("excerpt = %q, want a short passage from the source", excerpt.String())
	}
	if strings.Join(highlighted, "") != "uoc" {
		t.Fatalf("highlighted text = %q, want uoc", strings.Join(highlighted, ""))
	}
}

func TestSearchUsesRequestedLanguage(t *testing.T) {
	search := New([]Entry{
		{Type: "monster", ID: "fire-elemental", Name: "Elemental", Description: "Creatura di fuoco.", Language: "it"},
		{Type: "monster", ID: "fire-elemental", Name: "Elemental", Description: "A creature of fire.", Language: "en"},
	}, "en")

	if got := search.Find("fuoc"); len(got) != 0 {
		t.Fatalf("Find(fuoc) in English = %#v, want no results", got)
	}
}

func TestDescriptionExcerptKeepsOffsetsAfterWidthChangingCaseFold(t *testing.T) {
	search := New([]Entry{{Type: "monster", ID: "example", Name: "Example", Description: "K fuoco", Language: "it"}}, "it")

	got := search.Find("uoc")
	if len(got) != 1 || len(got[0].Excerpt) != 3 || !got[0].Excerpt[1].Match || got[0].Excerpt[1].Text != "uoc" {
		t.Fatalf("highlighted excerpt = %#v, want the source substring uoc", got)
	}
}

func TestFindCapsResultsAtTwenty(t *testing.T) {
	entries := make([]Entry, 25)
	for i := range entries {
		entries[i] = Entry{Type: "spell", ID: fmt.Sprintf("spell-%02d", i), Name: fmt.Sprintf("Spell %02d", i), Language: "en"}
	}
	search := New(entries, "en")

	got := search.Find("ell")
	if len(got) != 20 {
		t.Fatalf("Find(ell) returned %d results, want 20", len(got))
	}
	if got[0].ID != "spell-00" || got[19].ID != "spell-19" {
		t.Fatalf("first page identities = %q and %q, want spell-00 through spell-19", got[0].ID, got[19].ID)
	}
}

func TestFindRequiresThreeUnicodeCodePoints(t *testing.T) {
	query := New([]Entry{{Type: "spells", ID: "pie", Name: "piè", Language: "it", Edition: "5.5e"}}, "it")

	for _, fragment := range []string{"", "p", "iè"} {
		if got := query.Find(fragment); len(got) != 0 {
			t.Errorf("Find(%q) returned %#v, want no results", fragment, got)
		}
	}
	if got := query.Find("piè"); len(got) != 1 || got[0].ID != "pie" {
		t.Fatalf("Find(pie) = %#v, want the three-code-point match", got)
	}
}

func TestSearchUsesConfiguredEdition(t *testing.T) {
	search := NewForEdition([]Entry{{Type: "spell", ID: "old-spell", Name: "Old Spell", Description: "fuoco", Language: "it", Edition: "5e"}}, "it", "5.5e")

	if got := search.Find("uoc"); len(got) != 0 {
		t.Fatalf("Find(uoc) in 5.5e = %#v, want no results", got)
	}
}
