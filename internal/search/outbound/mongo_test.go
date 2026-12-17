//go:build e2e

package outbound

import (
	"testing"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
	searchquery "github.com/prodzombie/quintaedizione.api/internal/search"
	spellsout "github.com/prodzombie/quintaedizione.api/internal/spells/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/testutil/sliceacceptance"
)

func TestLoadImportedSpellForSearchAndDetail(t *testing.T) {
	client := sliceacceptance.Connect(t)
	ctx := t.Context()
	db := client.Database("search_spell_test_" + uuid.NewString())
	t.Cleanup(func() { _ = db.Drop(t.Context()) })

	const slug = "palla-di-fuoco"
	_, err := db.Collection("spells").InsertOne(ctx, bson.M{
		"_id": uuid.NewString(), "edition": "5.5e", "language": "it", "slug": slug,
		"data": bson.M{"slug": slug, "name": "Palla di fuoco", "desc": "Scaglia una sfera di fuoco."},
	})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := NewMongoRepository(db).Load(ctx, "5.5e", "it")
	if err != nil {
		t.Fatalf("load imported catalog: %v", err)
	}
	results := searchquery.NewForEdition(entries, "it", "5.5e").Find("uoc")
	if len(results) != 1 || results[0].Type != "spells" || results[0].ID != slug || results[0].Name != "Palla di fuoco" {
		t.Fatalf("loaded entries = %#v; search results = %#v, want the imported spell", entries, results)
	}
	detailCtx := cataloglanguage.WithLanguage(ctx, "it")
	detail, err := spellsout.NewMongoRepository(db, "5.5e").GetByID(detailCtx, slug)
	if err != nil || detail == nil || (*detail)["slug"] != slug {
		t.Fatalf("detail lookup = %v, %v; want spell %q", detail, err, slug)
	}
}

func TestD04LoadsEquipmentCategoryReference(t *testing.T) {
	client := sliceacceptance.Connect(t)
	ctx := t.Context()
	db := client.Database("search_equip_test_" + uuid.NewString())
	t.Cleanup(func() { _ = db.Drop(t.Context()) })
	_, err := db.Collection("equipment-categories").InsertOne(ctx, bson.M{
		"_id": uuid.NewString(), "edition": "5.5e", "language": "it", "slug": "adventuring-gear",
		"data": bson.M{"slug": "adventuring-gear", "name": "Equipaggiamento d'avventura"},
	})
	if err != nil {
		t.Fatal(err)
	}
	repository := NewMongoRepository(db)
	legacyEntries, err := repository.Load(ctx, "5.5e", "it")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range legacyEntries {
		if entry.Type == "equipment-categories" {
			t.Fatalf("legacy search entries contain equipment category: %#v", entry)
		}
	}
	entries, err := repository.LoadSearchDocuments(ctx, "5.5e", "it")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Type == "equipment-categories" && entry.ID == "adventuring-gear" && entry.Name == "Equipaggiamento d'avventura" {
			return
		}
	}
	t.Fatalf("loaded entries = %#v; want equipment category", entries)
}

func TestD05LoadsSubclassParentClassSlug(t *testing.T) {
	client := sliceacceptance.Connect(t)
	ctx := t.Context()
	db := client.Database("search_subclass_" + uuid.NewString())
	t.Cleanup(func() { _ = db.Drop(t.Context()) })
	_, err := db.Collection("subclasses").InsertOne(ctx, bson.M{"_id": uuid.NewString(), "edition": "5.5e", "language": "it", "slug": "path-of-the-berserker", "data": bson.M{"slug": "path-of-the-berserker", "name": "Cammino del Berserker", "class": bson.M{"slug": "barbarian"}}})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := NewMongoRepository(db).Load(ctx, "5.5e", "it")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.ID == "path-of-the-berserker" && entry.ClassSlug == "barbarian" {
			return
		}
	}
	t.Fatalf("entries = %#v; want subclass parent barbarian", entries)
}

func TestD07LoadsCastingFactsForFireball(t *testing.T) {
	client := sliceacceptance.Connect(t)
	ctx := t.Context()
	db := client.Database("search_spell_facts_" + uuid.NewString())
	t.Cleanup(func() { _ = db.Drop(t.Context()) })
	_, err := db.Collection("spells").InsertOne(ctx, bson.M{"_id": uuid.NewString(), "edition": "5.5e", "language": "it", "slug": "fireball", "data": bson.M{"slug": "fireball", "name": "Palla di fuoco", "level": int32(3), "range": "45 metri", "casting_time": "1 azione"}})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := NewMongoRepository(db).LoadSearchDocuments(ctx, "5.5e", "it")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.ID == "fireball" && entry.SpellLevel != nil && *entry.SpellLevel == 3 && entry.SpellRange == "45 metri" && entry.SpellCastingTime == "1 azione" {
			return
		}
	}
	t.Fatalf("entries = %#v; want spell summary tuple", entries)
}

func TestD08LoadsCombatFactsForMonster(t *testing.T) {
	client := sliceacceptance.Connect(t)
	ctx := t.Context()
	db := client.Database("search_monster_facts_" + uuid.NewString())
	t.Cleanup(func() { _ = db.Drop(t.Context()) })
	_, err := db.Collection("monsters").InsertOne(ctx, bson.M{"_id": uuid.NewString(), "edition": "5.5e", "language": "it", "slug": "goblin-guerriero", "data": bson.M{"slug": "goblin-guerriero", "name": "Goblin guerriero", "armor_class": bson.A{bson.M{"value": int32(15)}}, "hit_points": int32(10), "challenge_rating": "1/4"}})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := NewMongoRepository(db).LoadSearchDocuments(ctx, "5.5e", "it")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.ID == "goblin-guerriero" && entry.MonsterArmorClass != nil && *entry.MonsterArmorClass == 15 && entry.MonsterHitPoints != nil && *entry.MonsterHitPoints == 10 && entry.MonsterChallengeRating != nil && *entry.MonsterChallengeRating == 0.25 {
			return
		}
	}
	t.Fatalf("entries = %#v; want CA 15, HP 10, GS 1/4", entries)
}

func TestD09PreservesKnownZeroChallengeRating(t *testing.T) {
	client := sliceacceptance.Connect(t)
	ctx := t.Context()
	db := client.Database("search_zero_rating_" + uuid.NewString())
	t.Cleanup(func() { _ = db.Drop(t.Context()) })
	_, err := db.Collection("monsters").InsertMany(ctx, []any{
		bson.M{"_id": uuid.NewString(), "edition": "5.5e", "language": "it", "slug": "zero", "data": bson.M{"slug": "zero", "name": "Cespuglio risvegliato", "challenge_rating": "0"}},
		bson.M{"_id": uuid.NewString(), "edition": "5.5e", "language": "it", "slug": "missing", "data": bson.M{"slug": "missing", "name": "Sfida assente"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := NewMongoRepository(db).LoadSearchDocuments(ctx, "5.5e", "it")
	if err != nil {
		t.Fatal(err)
	}
	zeroPresent, missingAbsent := false, false
	for _, entry := range entries {
		if entry.ID == "zero" && entry.MonsterChallengeRating != nil && *entry.MonsterChallengeRating == 0 {
			zeroPresent = true
		}
		if entry.ID == "missing" && entry.MonsterChallengeRating == nil {
			missingAbsent = true
		}
	}
	if !zeroPresent || !missingAbsent {
		t.Fatalf("entries = %#v; zero present=%v missing absent=%v", entries, zeroPresent, missingAbsent)
	}
}

func TestD13AttachesLevelFeatureToOwningClass(t *testing.T) {
	client := sliceacceptance.Connect(t)
	ctx := t.Context()
	db := client.Database("search_class_feature_" + uuid.NewString())
	t.Cleanup(func() { _ = db.Drop(t.Context()) })
	_, err := db.Collection("classes").InsertOne(ctx, bson.M{"_id": uuid.NewString(), "edition": "5.5e", "language": "it", "slug": "barbarian", "data": bson.M{"slug": "barbarian", "name": "Barbaro"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Collection("features").InsertOne(ctx, bson.M{"_id": uuid.NewString(), "edition": "5.5e", "language": "it", "slug": "barbarian-rage", "data": bson.M{"slug": "barbarian-rage", "name": "Ira", "class": bson.M{"index": "barbarian", "name": "Barbaro"}, "level": bson.M{"name": "Barbaro 1"}, "description": "Il barbaro entra in ira."}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Collection("classes").InsertOne(ctx, bson.M{"_id": uuid.NewString(), "edition": "5e", "language": "it", "slug": "barbarian", "data": bson.M{"slug": "barbarian", "name": "Barbaro"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Collection("features").InsertOne(ctx, bson.M{"_id": uuid.NewString(), "edition": "5e", "language": "it", "slug": "rage", "data": bson.M{"index": "rage", "name": "Ira", "class": bson.M{"index": "barbarian"}, "level": bson.M{"name": "Barbaro 1"}, "desc": "Il barbaro entra in ira secondo le regole del 2014."}})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := NewMongoRepository(db).LoadSearchDocuments(ctx, "5.5e", "it")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.ID == "barbarian" {
			for _, section := range entry.Sections {
				if section.ID == "features/barbarian-rage" && section.Heading == "Ira · Barbaro 1" && section.Text == "Il barbaro entra in ira." {
					entries2014, err := NewMongoRepository(db).LoadSearchDocuments(ctx, "5e", "it")
					if err != nil {
						t.Fatal(err)
					}
					for _, oldEntry := range entries2014 {
						if oldEntry.ID == "barbarian" {
							for _, oldSection := range oldEntry.Sections {
								if oldSection.ID == "features/rage" && oldSection.Text == "Il barbaro entra in ira secondo le regole del 2014." {
									return
								}
							}
						}
					}
				}
			}
		}
	}
	t.Fatalf("entries = %#v; want Ira feature section on Barbaro", entries)
}
