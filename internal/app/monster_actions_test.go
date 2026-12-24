package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	monstersv1 "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	"github.com/prodzombie/quintaedizione.api/internal/mechanics"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestMultiattackDetailInventory(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		for _, loc := range []string{"en", "it"} {
			path := filepath.Join("..", "..", "data", "srd", edition, loc, "5e-SRD-Monsters.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var rows []map[string]any
			if err = json.Unmarshal(raw, &rows); err != nil {
				t.Fatal(err)
			}
			links, attacks := 0, 0
			for _, row := range rows {
				slug := row["slug"].(string)
				data, err := structpb.NewStruct(row)
				if err != nil {
					t.Fatal(err)
				}
				r := &pb.CatalogResource{
					Reference: &pb.Reference{Kind: "monsters", Slug: slug},
					Data:      data,
					Mechanics: mechanics.Project(edition, "monsters", row),
				}
				if err := (&App{}).catalogV2Detail(t.Context(), r); err != nil {
					t.Fatalf("%s/%s/%s: %v", edition, loc, slug, err)
				}
				n, refs := checkMonsterLinks(t, r)
				attacks += n
				links += refs
			}
			if attacks == 0 || links == 0 {
				t.Fatalf("%s/%s: no multiattacks found", edition, loc)
			}
			t.Logf("%s/%s: %d creatures, %d multiattacks, %d references", edition, loc, len(rows), attacks, links)
		}
	}
}

func checkMonsterLinks(t *testing.T, r *pb.CatalogResource) (attacks, links int) {
	t.Helper()
	slug := r.Reference.Slug
	m := r.GetMonster()
	ids := map[string]*monstersv1.MonsterAction{}
	spells := map[string]bool{}
	for _, group := range [][]*monstersv1.MonsterAction{m.Actions, m.BonusActions, m.SpecialAbilities, m.Reactions, m.LegendaryActions} {
		for _, a := range group {
			if a.Id == "" || ids[a.Id] != nil {
				t.Fatalf("%s: bad id %q", slug, a.Id)
			}
			ids[a.Id] = a
			for _, sp := range a.Spellcasting.GetSpells() {
				spells[sp.GetSlug()] = true
			}
		}
	}
	for _, a := range r.Mechanics.Actions {
		if ids[a.Id] == nil || ids[a.Id].Name != a.Name {
			t.Fatalf("%s: missing %s", slug, a.Id)
		}
		uses := append([]*pb.ActionUse{}, a.Sequence...)
		for _, c := range a.Choices {
			for _, o := range c.Options {
				uses = append(uses, o.Actions...)
			}
		}
		if (len(uses) > 0) != (ids[a.Id].MultiattackType != "") {
			t.Fatalf("%s: inconsistent multiattack %s", slug, a.Id)
		}
		if len(uses) > 0 {
			attacks++
		}
		for _, u := range uses {
			byID := ids[u.ActionId] != nil && u.Spell == nil
			bySpell := u.ActionId == "" && u.Spell.GetSlug() != "" && spells[u.Spell.GetSlug()]
			if !byID && !bySpell {
				t.Fatalf("%s: orphan %v", slug, u)
			}
			links++
		}
	}

	if len(r.Mechanics.Actions) != len(ids) {
		t.Fatalf("%s: %d actions with %d mechanics", slug, len(ids), len(r.Mechanics.Actions))
	}
	return attacks, links
}
