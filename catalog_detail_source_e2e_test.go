//go:build e2e

package e2e_test

import (
	"fmt"
	"strings"
)

var sourcePaths = map[string]map[string]string{
	"Monsters": {
		"hit_points":      "hit_points.value",
		"hit_dice":        "hit_points.dice",
		"hit_points_roll": "hit_points.roll",
		"strength":        "ability_scores.strength",
		"dexterity":       "ability_scores.dexterity",
		"constitution":    "ability_scores.constitution",
		"intelligence":    "ability_scores.intelligence",
		"wisdom":          "ability_scores.wisdom",
		"charisma":        "ability_scores.charisma",
	},
	"Spells": {
		"casting_time":             "casting.time",
		"ritual":                   "casting.ritual",
		"components":               "casting.components.codes",
		"material":                 "casting.components.material",
		"range":                    "targeting.range",
		"area_of_effect":           "targeting.area_of_effect",
		"duration":                 "duration.text",
		"concentration":            "duration.concentration",
		"attack_type":              "effects.attack_type",
		"dc":                       "effects.saving_throw",
		"additional_saving_throws": "effects.additional_saving_throws",
		"damage":                   "effects.damage",
		"heal_at_slot_level":       "effects.heal_at_slot_level",
	},
	"Equipment": {
		"weapon_category":      "weapon.weapon_category",
		"weapon_range":         "weapon.weapon_range",
		"category_range":       "weapon.category_range",
		"damage":               "weapon.damage",
		"two_handed_damage":    "weapon.two_handed_damage",
		"range":                "weapon.range",
		"throw_range":          "weapon.throw_range",
		"properties":           "weapon.properties",
		"mastery":              "weapon.mastery",
		"ammunition":           "weapon.ammunition",
		"armor_category":       "armor.armor_category",
		"armor_class":          "armor.armor_class",
		"str_minimum":          "armor.str_minimum",
		"stealth_disadvantage": "armor.stealth_disadvantage",
		"don_time":             "armor.don_time",
		"doff_time":            "armor.doff_time",
		"tool_category":        "tool.tool_category",
		"ability":              "tool.ability",
		"craft":                "tool.craft",
		"utilize":              "tool.utilize",
		"vehicle_category":     "vehicle.vehicle_category",
		"speed":                "vehicle.speed",
		"capacity":             "vehicle.capacity",
		"storage":              "container.storage",
		"contents":             "container.contents",
	},
	"Magic-Items": {
		"variant":    "variants.is_variant",
		"variants":   "variants.entries",
		"attunement": "attunement.required",
		"limited-to": "attunement.restriction",
	},
	"Classes": {
		"subclasses": "progression.subclass_references",
		"spells":     "spellcasting.spells",
	},
	"Subclasses": {
		"subclass_flavor": "flavor",
	},
	"Backgrounds": {
		"starting_proficiencies":     "benefits.starting_proficiencies",
		"language_options":           "benefits.language_options",
		"feature":                    "benefits.feature",
		"ability_scores":             "benefits.ability_scores",
		"feat":                       "benefits.feat",
		"proficiencies":              "benefits.proficiencies",
		"proficiency_choices":        "benefits.proficiency_choices",
		"starting_equipment":         "starting_equipment.items",
		"starting_gold":              "starting_equipment.money",
		"starting_equipment_options": "starting_equipment.starting_options",
		"equipment_options":          "starting_equipment.options",
		"personality_traits":         "characteristics.personality_traits",
		"ideals":                     "characteristics.ideals",
		"bonds":                      "characteristics.bonds",
		"flaws":                      "characteristics.flaws",
	},
	"Feats": {
		"prerequisites":        "prerequisites.required",
		"prerequisite_options": "prerequisites.options",
	},
	"Races": {
		"age":                   "characteristics.age",
		"alignment":             "characteristics.alignment",
		"size":                  "characteristics.size",
		"size_description":      "characteristics.size_description",
		"ability_bonuses":       "ability_bonuses.granted",
		"ability_bonus_options": "ability_bonuses.options",
		"languages":             "languages.granted",
		"language_options":      "languages.options",
		"language_desc":         "languages.description",
	},
	"Species": {
		"size":         "size.fixed",
		"size_options": "size.options",
	},
	"Proficiencies": {
		"reference":   "subject.reference",
		"classes":     "granted_by.classes",
		"races":       "granted_by.races",
		"backgrounds": "granted_by.backgrounds",
	},
	"Rules": {
		"parent":   "navigation.parent",
		"children": "navigation.children",
	},
}

func checkSourceDetail(resource string, source, public map[string]any) error {
	for key, value := range source {
		if key == "from_pdf" || key == "spell_list_declared" {
			continue
		}
		path := sourcePaths[resource][key]
		if path == "" {
			path = key
		}
		if key == "subject_kind" {
			path = "subject.kind"
		}
		if key == "image_asset" {
			path = "image"
			kind, name, _ := strings.Cut(value.(string), ":")
			value = "/api/images/" + kind + "/" + name + ".png"
		}
		if key == "desc" {
			path = "description"
		}
		target := detailAt(public, path)
		if resource == "Equipment-Categories" && key == "equipment" {
			value = categoryTargets(value.([]any))
		}
		if resource == "Magic-Items" && key == "limited-to" && target == nil {
			target = public["limited_to"]
		}
		if resource == "Classes" {
			events, _ := detailAt(public, "progression.events").([]any)
			switch key {
			case "starting_equipment", "starting_equipment_options", "proficiency_choices", "saving_throws", "proficiencies":
				target = classSourceFact(events, "starting_class", key)
			case "multi_classing":
				fields := value.(map[string]any)
				for k, v := range fields {
					if err := requireSourceValue(key+"."+k, v, classSourceFact(events, "multiclass_entry", k)); err != nil {
						return err
					}
				}
				continue
			}
		}
		if err := requireSourceValue(path, value, target); err != nil {
			return fmt.Errorf("%s: %w", resource, err)
		}
	}
	return nil
}

func categoryTargets(source []any) []any {
	targets := make([]any, 0, len(source))
	for _, entry := range source {
		ref := entry.(map[string]any)
		targets = append(targets, map[string]any{
			"kind":      ref["kind"],
			"reference": map[string]any{"slug": ref["slug"], "name": ref["name"]},
		})
	}
	return targets
}

func classSourceFact(events []any, kind, key string) any {
	for _, row := range events {
		event := row.(map[string]any)
		if event["type"] != kind {
			continue
		}
		switch key {
		case "saving_throws", "proficiencies":
			return detailAt(event, "grants."+key)
		case "starting_equipment":
			return detailAt(event, "grants.equipment")
		case "prerequisites", "prerequisite_options":
			return detailAt(event, "eligibility."+key)
		case "starting_equipment_options", "proficiency_choices":
			var choices = []any{}
			for _, entry := range event["choices"].([]any) {
				choice := entry.(map[string]any)
				if (choice["pool"] == "starting_equipment") == (key == "starting_equipment_options") {
					choices = append(choices, choice["source"])
				}
			}
			return choices
		}
	}
	return nil
}
