package mechanics

import (
	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"strings"
)

func projectEquipment(m *v2.Mechanics, o object) {
	s := &v2.EquipmentStats{Damage: damage(obj(o["damage"])), TwoHandedDamage: damage(obj(o["two_handed_damage"])), Mastery: ref("weapon-mastery-properties", o["mastery"])}
	m.Equipment = s
	c := obj(o["cost"])
	if q, ok := number(c["quantity"]); ok {
		unit := str(c["unit"])
		switch unit {
		case "mo":
			unit = "gp"
		case "ma":
			unit = "sp"
		case "mr":
			unit = "cp"
		}
		s.Cost = measure(q, unit, "currency")
	}
	if n, ok := number(o["weight"]); ok {
		s.Weight = measure(n, str(o["weight_unit"]), "mass")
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

func itemEquipment(m *v2.Mechanics, edition, id string) {
	bases := baseEquipment[id]
	if id == "dragon-scale-mail" || strings.HasPrefix(id, "dragon-scale-mail-") {
		m.BaseEquipment = ref("equipment", "scale-mail")
		return
	}
	if options := equipmentByEdition[edition][id]; len(options) > 0 {
		bases = options
	}
	if len(bases) == 0 {
		return
	}
	if len(bases) == 1 {
		m.BaseEquipment = ref("equipment", bases[0])
		return
	}
	c := &v2.Choice{Id: "base_equipment", Timing: "creation", Count: 1}
	for _, base := range bases {
		c.Options = append(c.Options, &v2.Selection{Id: base, Grants: []*v2.Grant{grant(ref("equipment", base))}})
	}
	m.Choices = append(m.Choices, c)
}

var bodyArmor = []string{"padded-armor", "leather-armor", "studded-leather-armor", "hide-armor", "chain-shirt", "scale-mail", "breastplate", "half-plate-armor", "ring-mail", "chain-mail", "splint-armor", "plate-armor"}

var baseEquipment = map[string][]string{
	"armor": bodyArmor, "armor-1": bodyArmor, "armor-2": bodyArmor, "armor-3": bodyArmor,
	"armor-of-resistance": bodyArmor, "armor-of-invulnerability": {"plate-armor"},
	"adamantine-armor": bodyArmor[4:], "mithral-armor": bodyArmor[4:],
	"glamoured-studded-leather-armor": {"studded-leather-armor"}, "glamoured-studded-leather": {"studded-leather-armor"},
	"animated-shield": {"shield"}, "arrow-catching-shield": {"shield"}, "shield": {"shield"}, "shield-1": {"shield"}, "shield-2": {"shield"}, "shield-3": {"shield"},
	"sentinel-shield": {"shield"}, "shield-of-missile-attraction": {"shield"}, "shield-of-the-cavalier": {"shield"}, "spellguard-shield": {"shield"},
	"dagger-of-venom": {"dagger"}, "dwarven-thrower": {"warhammer"}, "javelin-of-lightning": {"javelin"},
	"mace-of-disruption": {"mace"}, "mace-of-smiting": {"mace"}, "mace-of-terror": {"mace"}, "scimitar-of-speed": {"scimitar"}, "sun-blade": {"longsword"}, "trident-of-fish-command": {"trident"},
	"quarterstaff-of-the-acrobat": {"quarterstaff"}, "thunderous-greatclub": {"greatclub"},
}

var equipmentByEdition = map[string]map[string][]string{
	"5e":   {"armor-of-vulnerability": {"plate-armor"}, "demon-armor": {"plate-armor"}, "dwarven-plate": {"plate-armor"}, "elven-chain": {"chain-shirt"}, "mithral-armor": bodyArmor[3:], "plate-armor-of-etherealness": {"plate-armor"}, "hammer-of-thunderbolts": {"maul"}, "oathbow": {"longbow"}},
	"5.5e": {"armor-of-vulnerability": bodyArmor, "demon-armor": bodyArmor, "dwarven-plate": {"half-plate-armor", "plate-armor"}, "elven-chain": {"chain-mail", "chain-shirt"}, "plate-armor-of-etherealness": {"half-plate-armor", "plate-armor"}},
}
