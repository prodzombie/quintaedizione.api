package mechanics

import v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"

func projectEquipment(m *v2.Mechanics, o object) {
	s := &v2.EquipmentStats{Damage: damage(obj(o["damage"])), TwoHandedDamage: damage(obj(o["two_handed_damage"])), Mastery: ref("weapon-mastery-properties", o["mastery"])}
	m.Equipment = s
	if c := obj(o["cost"]); c != nil {
		if q, ok := number(c["quantity"]); ok {
			s.Cost = measure(q, str(c["unit"]), "currency")
		}
	}
	if n, ok := number(o["weight"]); ok {
		s.Weight = measure(n, "", "mass")
	}
	r := obj(o["range"])
	if n, ok := number(r["normal"]); ok {
		s.Range = measure(n, "ft", "length")
	}
	if n, ok := number(r["long"]); ok {
		s.LongRange = measure(n, "ft", "length")
	}
	for _, p := range arr(o["properties"]) {
		if r := ref("weapon-properties", p); r != nil {
			s.Properties = append(s.Properties, r)
		}
	}
	if a := obj(o["armor_class"]); a != nil {
		s.ArmorClass = ptr(a["base"])
		s.DexBonus = boolPtr(a["dex_bonus"])
		s.MaxDexBonus = ptr(a["max_bonus"])
	}
	for _, k := range []string{"str_minimum", "stealth_disadvantage"} {
		if v := value(o[k]); v != nil {
			m.Statistics = append(m.Statistics, stat(k, v))
		}
	}
}
