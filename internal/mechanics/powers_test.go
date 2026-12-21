package mechanics

import (
	"testing"

	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestSpellRulePreservesSave(t *testing.T) {
	m := &v2.Mechanics{Events: []*v2.Event{{Id: "save-1", Note: "Quando entra", Partial: true}}}
	addRules(m, &v2.Mechanics{Events: []*v2.Event{{Id: "save-1", Effects: []*v2.Effect{{Effect: &v2.Effect_End{End: "spell"}}}}}})
	if len(m.Events) != 1 || m.Events[0].Note != "Quando entra" || m.Events[0].Effects[0].GetEnd() != "spell" || m.Events[0].Partial {
		t.Fatal(m)
	}
}

func TestArmorPowers(t *testing.T) {
	for _, ed := range []string{"5e", "5.5e"} {
		m := Project(ed, "magic-items", object{"slug": "armor-of-invulnerability"})
		want := 1
		if ed == "5.5e" {
			want = 3
		}
		if m.BaseEquipment.GetSlug() != "plate-armor" || len(m.Modifiers) != want || len(m.Actions) != 1 {
			t.Fatal(ed, m)
		}
		a := m.Actions[0]
		if a.Activation.Costs[0].Resource != m.Resources[0].Id || len(a.Events[0].Effects) != want || a.Events[0].Effects[0].Duration.Time.Quantity != 10 || a.Events[0].Effects[0].Duration.EndsWhen[0] != "unequipped" {
			t.Fatal(a)
		}
		eq := recordsBySlug(t, ed, "it", "Equipment")
		for _, r := range recordsBySlug(t, ed, "it", "Magic-Items") {
			m := Project(ed, "magic-items", r)
			if base := m.BaseEquipment; base != nil && eq[base.Slug] == nil {
				t.Errorf("%s %s base %v", ed, slug(r), base)
			}
			for _, c := range m.Choices {
				if c.Timing != "creation" {
					continue
				}
				seen := map[string]bool{}
				for _, o := range c.Options {
					if o.Id == "" || seen[o.Id] {
						t.Fatalf("%s invalid choice %v", slug(r), o)
					}
					seen[o.Id] = true
				}
			}
		}
	}
}

func TestOptionalSpellModes(t *testing.T) {
	for _, tc := range []struct{ ed, slug string }{{"5e", "arcanists-magic-aura"}, {"5e", "private-sanctum"}, {"5.5e", "private-sanctum"}} {
		c := Project(tc.ed, "spells", object{"slug": tc.slug}).Choices[0]
		if !c.UpTo || c.Count != int32(len(c.Options)) {
			t.Error(tc, c)
		}
	}
}

func TestCatalogPowerCoverage(t *testing.T) {
	for _, ed := range []string{"5e", "5.5e"} {
		for _, lang := range []string{"en", "it"} {
			for kind, file := range map[string]string{"spells": "Spells", "magic-items": "Magic-Items"} {
				for _, row := range catalogRecords(t, ed, lang, file) {
					key := ed + "/" + lang + "/" + slug(row)
					m := Project(ed, kind, row)
					if len(m.Actions) > 0 && len(m.Activations) > 0 {
						t.Errorf("%s has duplicate activations", key)
					}
					resources := map[string]bool{}
					for _, r := range m.Resources {
						resources[r.Id] = true
					}
					covered := false
					var check func(protoreflect.Message)
					check = func(msg protoreflect.Message) {
						switch v := msg.Interface().(type) {
						case *v2.Resource:
							return
						case *v2.Choice:
							if v.Id == "base_equipment" {
								return
							}
						case *v2.Event:
							if kind == "spells" && v.Check != nil && len(v.Effects) == 0 {
								t.Errorf("%s %s has no consequence", key, v.Id)
							}
						case *v2.Cost:
							if _, ok := resources[v.Resource]; !ok {
								t.Errorf("%s unknown cost %s", key, v.Resource)
							}
							resources[v.Resource] = false
						case *v2.Grant:
							if id := v.GetCast().GetResource(); id != "" {
								if _, ok := resources[id]; !ok {
									t.Errorf("%s invalid resource %s", key, id)
								}
								resources[id] = false
							}
							covered = covered || v.Grant != nil
						case *v2.Effect:
							covered = covered || v.Effect != nil
						case *v2.Modifier:
							covered = true
						case *v2.Rule:
							if v.Kind == "" {
								t.Errorf("%s empty rule", key)
							}
						}
						msg.Range(func(f protoreflect.FieldDescriptor, val protoreflect.Value) bool {
							if f.Message() != nil {
								if f.IsList() {
									l := val.List()
									for i := 0; i < l.Len(); i++ {
										check(l.Get(i).Message())
									}
								} else {
									check(val.Message())
								}
							}
							return true
						})
					}
					check(m.ProtoReflect())
					for _, r := range m.Resources {
						if resources[r.Id] {
							t.Errorf("%s resource %s has no linked use", key, r.Id)
						}
					}
					if !covered {
						t.Errorf("%s lacks a structured outcome", key)
					}
				}
			}
		}
	}
}
