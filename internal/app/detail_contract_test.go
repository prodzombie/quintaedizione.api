package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"gopkg.in/yaml.v3"
)

func checkDetailValue(t *testing.T, schema, property, message, wantSchema, wantMessage string) {
	t.Helper()
	response := httptest.NewRecorder()
	contractApp(t).Router().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	var document struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]struct {
					Reference string `yaml:"$ref"`
				}
			}
		}
	}
	if err := yaml.Unmarshal(response.Body.Bytes(), &document); err != nil {
		t.Fatal(err)
	}
	if got := document.Components.Schemas[schema].Properties[property].Reference; got != "#/components/schemas/"+wantSchema {
		t.Errorf("%s.%s references %q, want %s", schema, property, got, wantSchema)
	}
	descriptor, err := protoregistry.GlobalFiles.FindDescriptorByName(protoreflect.FullName(message))
	if err != nil {
		t.Fatal(err)
	}
	field := descriptor.(protoreflect.MessageDescriptor).Fields().ByName(protoreflect.Name(property))
	if field == nil || field.Message() == nil || string(field.Message().FullName()) != wantMessage {
		t.Errorf("%s.%s must use %s", message, property, wantMessage)
	}
}

func TestCatalogReferenceContract(t *testing.T) {
	checkDetailValue(t, "SpellDetail", "school", "spells.v1.Spell", "SRDReference", "catalog.v1.Reference")
	checkDetailValue(t, "SkillDetail", "ability_score", "abilities.v1.Skill", "SRDReference", "catalog.v1.Reference")
	checkDetailValue(t, "MonsterDamage", "damage_type", "monsters.v1.MonsterDamage", "SRDReference", "catalog.v1.Reference")
}

func TestCatalogMoneyContract(t *testing.T) {
	checkDetailValue(t, "EquipmentDetail", "cost", "equipment.v1.Equipment", "Money", "catalog.v1.Money")
	checkDetailValue(t, "BackgroundStartingEquipment", "money", "backgrounds.v1.StartingEquipment", "Money", "catalog.v1.Money")
}

func TestMonsterDescriptionContract(t *testing.T) {
	message, err := protoregistry.GlobalFiles.FindDescriptorByName("monsters.v1.Monster")
	if err != nil {
		t.Fatal(err)
	}
	field := message.(protoreflect.MessageDescriptor).Fields().ByName("description")
	if field.Cardinality() != protoreflect.Repeated || field.Kind() != protoreflect.StringKind {
		t.Fatal("Monster.description must be ordered paragraphs")
	}
}
