package classes

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"testing"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestService_ListClasses(t *testing.T) {
	ctx := context.Background()
	logger := newTestLogger()

	t.Run("success", func(t *testing.T) {
		expectedClasses := []Class{
			{Slug: "barbarian", Name: "Barbarian", HitDie: 12},
			{Slug: "wizard", Name: "Wizard", HitDie: 6},
		}

		repo := &MockRepository{
			ListFunc: func(_ context.Context, filter ClassesListFilter) ([]Class, bool, error) {
				return expectedClasses, true, nil
			},
		}

		service := NewService(repo, logger)
		filter := ClassesListFilter{ListFilter: shared.ListFilter{Limit: 20}}

		result, hasMore, err := service.ListClasses(ctx, filter)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !hasMore {
			t.Error("expected another page")
		}
		if len(result) != 2 {
			t.Errorf("expected 2 classes, got %d", len(result))
		}
	})

	t.Run("repository error", func(t *testing.T) {
		repo := &MockRepository{
			ListFunc: func(_ context.Context, _ ClassesListFilter) ([]Class, bool, error) {
				return nil, false, errors.New("database error")
			},
		}

		service := NewService(repo, logger)
		filter := ClassesListFilter{ListFilter: shared.ListFilter{Limit: 20}}

		_, _, err := service.ListClasses(ctx, filter)

		if err == nil {
			t.Fatal("expected error, got nil")
		}
		var appErr *shared.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %T", err)
		}
		if appErr.HTTPStatus != 500 {
			t.Errorf("expected status 500, got %d", appErr.HTTPStatus)
		}
	})

	t.Run("empty result", func(t *testing.T) {
		repo := &MockRepository{
			ListFunc: func(_ context.Context, _ ClassesListFilter) ([]Class, bool, error) {
				return []Class{}, false, nil
			},
		}

		service := NewService(repo, logger)
		filter := ClassesListFilter{ListFilter: shared.ListFilter{Limit: 20}}

		result, hasMore, err := service.ListClasses(ctx, filter)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if hasMore {
			t.Error("expected no next page")
		}
		if len(result) != 0 {
			t.Errorf("expected 0 classes, got %d", len(result))
		}
	})
}

func TestService_GetClass(t *testing.T) {
	ctx := context.Background()
	logger := newTestLogger()

	t.Run("success", func(t *testing.T) {
		expectedClass := &Class{
			Slug:   "barbarian",
			Name:   "Barbarian",
			HitDie: 12,
		}

		repo := &MockRepository{
			GetByIDFunc: func(_ context.Context, id string) (*Class, error) {
				if id == "barbarian" {
					return expectedClass, nil
				}
				return nil, nil
			},
		}

		service := NewService(repo, logger)

		result, err := service.GetClass(ctx, "barbarian")

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Slug != "barbarian" {
			t.Errorf("expected slug 'barbarian', got '%s'", result.Slug)
		}
		if result.Name != "Barbarian" {
			t.Errorf("expected name 'Barbarian', got '%s'", result.Name)
		}
	})

	t.Run("not found", func(t *testing.T) {
		repo := &MockRepository{
			GetByIDFunc: func(_ context.Context, _ string) (*Class, error) {
				return nil, nil
			},
		}

		service := NewService(repo, logger)

		_, err := service.GetClass(ctx, "nonexistent")

		if err == nil {
			t.Fatal("expected error, got nil")
		}
		var appErr *shared.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %T", err)
		}
		if appErr.HTTPStatus != 404 {
			t.Errorf("expected status 404, got %d", appErr.HTTPStatus)
		}
	})

	t.Run("repository error", func(t *testing.T) {
		repo := &MockRepository{
			GetByIDFunc: func(_ context.Context, _ string) (*Class, error) {
				return nil, errors.New("database error")
			},
		}

		service := NewService(repo, logger)

		_, err := service.GetClass(ctx, "barbarian")

		if err == nil {
			t.Fatal("expected error, got nil")
		}
		var appErr *shared.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %T", err)
		}
		if appErr.HTTPStatus != 500 {
			t.Errorf("expected status 500, got %d", appErr.HTTPStatus)
		}
	})
}

func TestService_GetClassDetailIncludesProgression(t *testing.T) {
	service := NewService(&MockRepository{
		GetByIDFunc: func(_ context.Context, id string) (*Class, error) {
			return &Class{Slug: id, Name: "Barbarian", HitDie: 12}, nil
		},
		LoadClassProgressionFunc: func(_ context.Context, id string) (ClassProgressionSource, error) {
			return ClassProgressionSource{
				Levels:     []LevelReferences{{Number: 1, FeatureIDs: []string{"rage"}}},
				Subclasses: []Subclass{{Slug: "berserker", Name: "Berserker"}},
				Features:   map[string]Feature{"rage": {ID: "rage", Name: "Ira"}},
			}, nil
		},
	}, newTestLogger())

	class, err := service.GetClassDetail(context.Background(), "barbarian", "en")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if class.Progression == nil || len(class.Progression.Levels) != 1 || class.Progression.Levels[0].Features[0].ID != "rage" {
		t.Fatalf("class progression = %+v, want level 1 with rage", class.Progression)
	}
	if len(class.Progression.Subclasses) != 1 || class.Progression.Subclasses[0].Slug != "berserker" {
		t.Fatalf("subclasses = %+v, want berserker", class.Progression.Subclasses)
	}
}

func TestService_GetClassDetailBuildsStartingClassEvent(t *testing.T) {
	savingThrows := []Reference{{Slug: "str", Name: "STR"}, {Slug: "con", Name: "CON"}}
	proficiencies := []Reference{
		{Slug: "skill-athletics", Name: "Skill: Athletics"},
		{Slug: "saving-throw-str", Name: "Saving Throw: STR"},
		{Slug: "martial-weapons", Name: "Martial Weapons"},
	}
	skillOptions := []Option{
		{Item: &Reference{Slug: "skill-animal-handling", Name: "Skill: Animal Handling"}},
		{Item: &Reference{Slug: "skill-perception", Name: "Skill: Perception"}},
	}
	instrumentOptions := []Option{
		{Item: &Reference{Slug: "lute", Name: "Lute"}},
		{Item: &Reference{Slug: "flute", Name: "Flute"}},
	}
	choices := []Choice{
		{Description: "Choose two skills", Choose: 2, From: OptionSet{Options: &skillOptions}},
		{Description: "Choose one musical instrument", Choose: 1, From: OptionSet{Options: &instrumentOptions}},
	}
	startingEquipment := []StartingItem{
		{Equipment: Reference{Slug: "shield", Name: "Shield"}, Quantity: 1},
		{Equipment: Reference{Slug: "javelin", Name: "Javelin"}, Quantity: 4},
	}
	equipmentOptions := []Choice{{
		Description: "Choose a weapon bundle", Choose: 1, Type: "equipment",
		From: OptionSet{Type: "options_array", Options: &[]Option{{Type: "choice", Choice: &Choice{Choose: 1}}}},
	}}

	service := NewService(&MockRepository{
		GetByIDFunc: func(_ context.Context, id string) (*Class, error) {
			return &Class{Slug: id, ClassFields: ClassFields{
				SavingThrows: &savingThrows, Proficiencies: &proficiencies,
				ProficiencyChoices: &choices, StartingEquipment: &startingEquipment,
				StartingEquipmentOptions: &equipmentOptions,
			}}, nil
		},
		LoadClassProgressionFunc: func(_ context.Context, _ string) (ClassProgressionSource, error) {
			return ClassProgressionSource{}, nil
		},
	}, newTestLogger())

	class, err := service.GetClassDetail(context.Background(), "barbarian", "en")
	if err != nil {
		t.Fatalf("GetClassDetail: %v", err)
	}
	if len(class.Events) != 1 || class.Events[0].Type != StartingClassEvent {
		t.Fatalf("events = %+v, want one starting_class event", class.Events)
	}
	grants := class.Events[0].Grants
	if len(grants.SavingThrows) != 2 || grants.SavingThrows[0].Slug != "str" || grants.SavingThrows[1].Slug != "con" {
		t.Errorf("saving throws = %v, want [str con]", grants.SavingThrows)
	}
	if !reflect.DeepEqual(grants.Proficiencies, proficiencies) {
		t.Errorf("proficiencies = %v, want ordered source references", grants.Proficiencies)
	}
	if len(grants.SkillProficiencies) != 1 || grants.SkillProficiencies[0] != "athletics" {
		t.Errorf("automatic skill proficiencies = %v, want [athletics]", grants.SkillProficiencies)
	}
	if len(grants.Equipment) != 2 || grants.Equipment[1].Quantity != 4 {
		t.Errorf("starting equipment = %v, want both equipment bundles", grants.Equipment)
	}
	gotChoices := class.Events[0].Choices
	if len(gotChoices) != 3 {
		t.Fatalf("choice pools = %+v, want skills, instruments, equipment", gotChoices)
	}
	if gotChoices[0].Pool != "skill_proficiencies" || gotChoices[0].Count != 2 || !reflect.DeepEqual(gotChoices[0].EligibleIDs, []string{"animal-handling", "perception"}) {
		t.Errorf("skill choice = %+v, want count 2 and its eligible skill IDs", gotChoices[0])
	}
	if gotChoices[1].Pool != "proficiencies" || gotChoices[1].Count != 1 || gotChoices[1].Source == nil || gotChoices[1].Source.From.Options == nil || len(*gotChoices[1].Source.From.Options) != 2 {
		t.Errorf("instrument choice = %+v, want independent generic pool with both source IDs", gotChoices[1])
	}
	if gotChoices[2].Pool != "starting_equipment" || gotChoices[2].Source == nil || gotChoices[2].Source.From.Options == nil || len(*gotChoices[2].Source.From.Options) != 1 {
		t.Errorf("starting equipment choice = %+v, want its full nested option bundle", gotChoices[2])
	}
}

func TestService_GetClassDetailPreservesNestedMonkProficiencyChoices(t *testing.T) {
	artisanTools := Choice{Description: "artisan's tools", Choose: 1, Type: "proficiencies", From: OptionSet{
		Type: "options_array", Options: &[]Option{{Type: "reference", Item: &Reference{Slug: "alchemists-supplies", Name: "Alchemist's Supplies"}}},
	}}
	instrument := Choice{Description: "musical instrument", Choose: 1, Type: "proficiencies", From: OptionSet{
		Type: "options_array", Options: &[]Option{{Type: "reference", Item: &Reference{Slug: "lute", Name: "Lute"}}},
	}}
	monkOptions := []Option{
		{Type: "choice", Choice: &artisanTools},
		{Type: "choice", Choice: &instrument},
	}
	choices := []Choice{{
		Description: "Scegli uno strumento o un set di strumenti da artigiano",
		Choose:      1,
		Type:        "proficiencies",
		From:        OptionSet{Type: "options_array", Options: &monkOptions},
	}}
	service := NewService(&MockRepository{
		GetByIDFunc: func(_ context.Context, id string) (*Class, error) {
			return &Class{Slug: id, ClassFields: ClassFields{ProficiencyChoices: &choices}}, nil
		},
		LoadClassProgressionFunc: func(_ context.Context, _ string) (ClassProgressionSource, error) {
			return ClassProgressionSource{}, nil
		},
	}, newTestLogger())

	class, err := service.GetClassDetail(context.Background(), "monk", "en")
	if err != nil {
		t.Fatalf("GetClassDetail: %v", err)
	}
	eventChoices := class.Events[0].Choices
	if len(eventChoices) != 1 || eventChoices[0].Pool != "proficiencies" || eventChoices[0].Source == nil {
		t.Fatalf("nested choice pool = %+v, want one generic proficiency pool with source tree", eventChoices)
	}
	options := eventChoices[0].Source.From.Options
	if eventChoices[0].Source.Description != "Scegli uno strumento o un set di strumenti da artigiano" || options == nil || len(*options) != 2 {
		t.Fatalf("source choice = %+v, want translated description and both nested options", eventChoices[0].Source)
	}
	if (*options)[0].Choice == nil || (*options)[0].Choice.From.Options == nil || (*(*options)[0].Choice.From.Options)[0].Item.Slug != "alchemists-supplies" {
		t.Errorf("artisan tool branch = %+v, want the nested eligible proficiency reference", (*options)[0])
	}
}

func TestService_GetClassDetailBuildsMulticlassEntryEvent(t *testing.T) {
	proficiencies := []Reference{{Slug: "light-armor", Name: "Light Armor"}, {Slug: "shields", Name: "Shields"}}
	abilityOptions := []Option{
		{AbilityScore: &Reference{Slug: "str", Name: "STR"}, MinimumScore: 13},
		{AbilityScore: &Reference{Slug: "dex", Name: "DEX"}, MinimumScore: 13},
	}
	multiclassing := &MultiClassing{
		PrerequisiteOptions: &Choice{Description: "Strength or Dexterity 13", Choose: 1, From: OptionSet{Options: &abilityOptions}},
		Proficiencies:       &proficiencies,
	}
	service := NewService(&MockRepository{
		GetByIDFunc: func(_ context.Context, id string) (*Class, error) {
			return &Class{Slug: id, ClassFields: ClassFields{MultiClassing: multiclassing}}, nil
		},
		LoadClassProgressionFunc: func(_ context.Context, _ string) (ClassProgressionSource, error) {
			return ClassProgressionSource{}, nil
		},
	}, newTestLogger())

	class, err := service.GetClassDetail(context.Background(), "fighter", "en")
	if err != nil {
		t.Fatalf("GetClassDetail: %v", err)
	}
	if len(class.Events) != 2 || class.Events[1].Type != MulticlassEntryEvent {
		t.Fatalf("events = %+v, want starting_class then multiclass_entry", class.Events)
	}
	event := class.Events[1]
	if len(event.Grants.Proficiencies) != 2 || event.Grants.Proficiencies[0].Slug != "light-armor" || event.Grants.Proficiencies[1].Slug != "shields" {
		t.Errorf("multiclass grants = %+v, want light armor and shields", event.Grants)
	}
	if event.Eligibility == nil || event.Eligibility.PrerequisiteOptions == nil || event.Eligibility.PrerequisiteOptions.Choose != 1 || event.Eligibility.PrerequisiteOptions.From.Options == nil || len(*event.Eligibility.PrerequisiteOptions.From.Options) != 2 {
		t.Errorf("multiclass eligibility = %+v, want preserved OR prerequisite options", event.Eligibility)
	}
}

func TestService_GetClassDetailBuildsLevelEventsWithSubclassEligibility(t *testing.T) {
	service := NewService(&MockRepository{
		GetByIDFunc: func(_ context.Context, id string) (*Class, error) {
			return &Class{Slug: id}, nil
		},
		LoadClassProgressionFunc: func(_ context.Context, _ string) (ClassProgressionSource, error) {
			return ClassProgressionSource{
				Levels: []LevelReferences{
					{Number: 1, FeatureIDs: []string{"rage"}},
					{Number: 3, SubclassID: "berserker", FeatureIDs: []string{"rage"}},
				},
				Subclasses: []Subclass{{Slug: "berserker", Name: "Berserker"}},
				Features: map[string]Feature{
					"rage": {ID: "rage", Name: "Rage", Description: []string{"Enter a rage."}},
				},
			}, nil
		},
	}, newTestLogger())

	class, err := service.GetClassDetail(context.Background(), "barbarian", "en")
	if err != nil {
		t.Fatalf("GetClassDetail: %v", err)
	}
	if len(class.FeatureDefinitions) != 1 || class.FeatureDefinitions[0].ID != "rage" || !reflect.DeepEqual(class.FeatureDefinitions[0].Description, []string{"Enter a rage."}) {
		t.Fatalf("feature definitions = %+v, want one full rage definition", class.FeatureDefinitions)
	}
	if len(class.Events) != 3 {
		t.Fatalf("events = %+v, want starting_class and two class_level events", class.Events)
	}
	levelOne := class.Events[1]
	if levelOne.Type != ClassLevelEvent || levelOne.Level != 1 || !reflect.DeepEqual(levelOne.Grants.FeatureIDs, []string{"rage"}) {
		t.Errorf("level 1 event = %+v, want rage feature ID", levelOne)
	}
	subclassLevel := class.Events[2]
	if subclassLevel.Type != ClassLevelEvent || subclassLevel.Level != 3 || subclassLevel.SubclassSlug != "berserker" || !reflect.DeepEqual(subclassLevel.Grants.FeatureIDs, []string{"rage"}) {
		t.Errorf("subclass level event = %+v, want berserker-conditioned rage grant", subclassLevel)
	}
}

func TestService_GetClassDetailScales2024RageForBarbarianLevel(t *testing.T) {
	uses, damage := 2, 2
	service := NewService(&MockRepository{
		GetByIDFunc: func(_ context.Context, id string) (*Class, error) {
			return &Class{Slug: id}, nil
		},
		LoadClassProgressionFunc: func(_ context.Context, _ string) (ClassProgressionSource, error) {
			return ClassProgressionSource{
				Levels: []LevelReferences{
					{Number: 1, FeatureIDs: []string{"barbarian-rage"}, RageCount: &uses, RageDamageBonus: &damage},
					{Number: 2, RageCount: &uses, RageDamageBonus: &damage},
				},
				Features: map[string]Feature{
					"barbarian-rage": {ID: "barbarian-rage", Name: "Rage", Description: []string{"Enter a rage."}},
				},
			}, nil
		},
	}, newTestLogger())

	class, err := service.GetClassDetail(context.Background(), "barbarian", "en")
	if err != nil {
		t.Fatalf("GetClassDetail: %v", err)
	}
	if len(class.FeatureDefinitions) != 1 {
		t.Fatalf("features = %+v, want one shared rage definition", class.FeatureDefinitions)
	}
	rage := class.FeatureDefinitions[0]
	if rage.Resource == nil || rage.Resource.Name != "rage" || !reflect.DeepEqual(rage.Resource.Recovery, []ResourceRecovery{{Rest: "short_rest", Amount: "one"}, {Rest: "long_rest", Amount: "all"}}) {
		t.Errorf("2024 rage resource = %+v, want short rest one and long rest all", rage.Resource)
	}
	var levelTwo *FeatureScale
	for i := range rage.Scales {
		if rage.Scales[i].ClassLevel == 2 {
			levelTwo = &rage.Scales[i]
		}
	}
	if levelTwo == nil || levelTwo.MaximumUses == nil || *levelTwo.MaximumUses != 2 || levelTwo.DamageBonus == nil || *levelTwo.DamageBonus != 2 || levelTwo.Unlimited {
		t.Errorf("barbarian level 2 rage scale = %+v, want two uses and +2 damage", levelTwo)
	}
}

func TestService_GetClassDetailRepresents2014UnlimitedRage(t *testing.T) {
	uses, damage, unlimitedUses, level20Damage := 2, 2, 9999, 4
	service := NewService(&MockRepository{
		GetByIDFunc: func(_ context.Context, id string) (*Class, error) {
			return &Class{Slug: id}, nil
		},
		LoadClassProgressionFunc: func(_ context.Context, _ string) (ClassProgressionSource, error) {
			return ClassProgressionSource{
				Levels: []LevelReferences{
					{Number: 2, RageCount: &uses, RageDamageBonus: &damage},
					{Number: 20, RageCount: &unlimitedUses, RageDamageBonus: &level20Damage},
				},
				Features: map[string]Feature{"rage": {ID: "rage", Name: "Rage", Description: []string{"Enter a rage."}}},
			}, nil
		},
	}, newTestLogger())

	class, err := service.GetClassDetail(context.Background(), "barbarian", "en")
	if err != nil {
		t.Fatalf("GetClassDetail: %v", err)
	}
	rage := class.FeatureDefinitions[0]
	if !reflect.DeepEqual(rage.Resource.Recovery, []ResourceRecovery{{Rest: "long_rest", Amount: "all"}}) {
		t.Errorf("2014 rage recovery = %+v, want long rest all", rage.Resource.Recovery)
	}
	var level20 *FeatureScale
	for i := range rage.Scales {
		if rage.Scales[i].ClassLevel == 20 {
			level20 = &rage.Scales[i]
		}
	}
	if level20 == nil || !level20.Unlimited || level20.MaximumUses != nil || level20.DamageBonus == nil || *level20.DamageBonus != 4 {
		t.Errorf("level 20 Rage scale = %+v, want unlimited uses and +4 damage", level20)
	}
}

func TestService_GetClassDetailIncludesStartingSkillProficiencyEvents(t *testing.T) {
	proficiencies := []Reference{{Slug: "skill-athletics"}, {Slug: "simple-weapons"}}
	skillOptions := []Option{
		{Item: &Reference{Slug: "skill-animal-handling"}},
		{Item: &Reference{Slug: "skill-perception"}},
	}
	toolOptions := []Option{{Item: &Reference{Slug: "tool-lute"}}}
	choices := []Choice{
		{Choose: 2, From: OptionSet{Options: &skillOptions}},
		{Choose: 1, From: OptionSet{Options: &toolOptions}},
	}
	service := NewService(&MockRepository{
		GetByIDFunc: func(_ context.Context, id string) (*Class, error) {
			return &Class{Slug: id, ClassFields: ClassFields{Proficiencies: &proficiencies, ProficiencyChoices: &choices}}, nil
		},
		LoadClassProgressionFunc: func(_ context.Context, _ string) (ClassProgressionSource, error) {
			return ClassProgressionSource{}, nil
		},
	}, newTestLogger())

	class, err := service.GetClassDetail(context.Background(), "bard", "en")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(class.Events) == 0 || !reflect.DeepEqual(class.Events[0].Grants.SkillProficiencies, []string{"athletics"}) {
		t.Fatalf("starting class event grants = %+v, want skill [athletics]", class.Events)
	}
	if len(class.Events[0].Choices) != 2 {
		t.Fatalf("starting class event choices = %+v, want separate skill and tool pools", class.Events[0].Choices)
	}
	choice := class.Events[0].Choices[0]
	if choice.Pool != "skill_proficiencies" || choice.Count != 2 || !reflect.DeepEqual(choice.EligibleIDs, []string{"animal-handling", "perception"}) {
		t.Fatalf("starting skill choice = %+v, want count 2 and [animal-handling perception]", choice)
	}
}

func TestService_ListSubclasses(t *testing.T) {
	ctx := context.Background()
	logger := newTestLogger()

	t.Run("success", func(t *testing.T) {
		parentClass := &Class{Slug: "barbarian", Name: "Barbarian"}
		expectedSubclasses := []Subclass{
			{Slug: "berserker", Name: "Berserker"},
			{Slug: "totem", Name: "Totem"},
		}

		repo := &MockRepository{
			GetByIDFunc: func(_ context.Context, id string) (*Class, error) {
				if id == "barbarian" {
					return parentClass, nil
				}
				return nil, nil
			},
			ListSubclassesFunc: func(_ context.Context, classID string, _ shared.CursorListFilter) ([]Subclass, bool, error) {
				if classID == "barbarian" {
					return expectedSubclasses, true, nil
				}
				return nil, false, nil
			},
		}

		service := NewService(repo, logger)
		filter := shared.CursorListFilter{ListFilter: shared.ListFilter{Limit: 20}}

		result, hasMore, err := service.ListSubclasses(ctx, "barbarian", filter)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !hasMore {
			t.Error("expected another page")
		}
		if len(result) != 2 {
			t.Errorf("expected 2 subclasses, got %d", len(result))
		}
	})

	t.Run("parent class not found", func(t *testing.T) {
		repo := &MockRepository{
			GetByIDFunc: func(_ context.Context, _ string) (*Class, error) {
				return nil, nil
			},
		}

		service := NewService(repo, logger)
		filter := shared.CursorListFilter{ListFilter: shared.ListFilter{Limit: 20}}

		_, _, err := service.ListSubclasses(ctx, "nonexistent", filter)

		if err == nil {
			t.Fatal("expected error, got nil")
		}
		var appErr *shared.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %T", err)
		}
		if appErr.HTTPStatus != 404 {
			t.Errorf("expected status 404, got %d", appErr.HTTPStatus)
		}
	})

	t.Run("repository error on get parent", func(t *testing.T) {
		repo := &MockRepository{
			GetByIDFunc: func(_ context.Context, _ string) (*Class, error) {
				return nil, errors.New("database error")
			},
		}

		service := NewService(repo, logger)
		filter := shared.CursorListFilter{ListFilter: shared.ListFilter{Limit: 20}}

		_, _, err := service.ListSubclasses(ctx, "barbarian", filter)

		if err == nil {
			t.Fatal("expected error, got nil")
		}
		var appErr *shared.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %T", err)
		}
		if appErr.HTTPStatus != 500 {
			t.Errorf("expected status 500, got %d", appErr.HTTPStatus)
		}
	})

	t.Run("repository error on list subclasses", func(t *testing.T) {
		parentClass := &Class{Slug: "barbarian", Name: "Barbarian"}

		repo := &MockRepository{
			GetByIDFunc: func(_ context.Context, _ string) (*Class, error) {
				return parentClass, nil
			},
			ListSubclassesFunc: func(_ context.Context, _ string, _ shared.CursorListFilter) ([]Subclass, bool, error) {
				return nil, false, errors.New("database error")
			},
		}

		service := NewService(repo, logger)
		filter := shared.CursorListFilter{ListFilter: shared.ListFilter{Limit: 20}}

		_, _, err := service.ListSubclasses(ctx, "barbarian", filter)

		if err == nil {
			t.Fatal("expected error, got nil")
		}
		var appErr *shared.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %T", err)
		}
		if appErr.HTTPStatus != 500 {
			t.Errorf("expected status 500, got %d", appErr.HTTPStatus)
		}
	})
}

func TestService_GetSubclass(t *testing.T) {
	ctx := context.Background()
	logger := newTestLogger()

	t.Run("success", func(t *testing.T) {
		parentClass := &Class{Slug: "barbarian", Name: "Barbarian"}
		expectedSubclass := &Subclass{
			Slug: "berserker",
			Name: "Berserker",
		}

		repo := &MockRepository{
			GetByIDFunc: func(_ context.Context, id string) (*Class, error) {
				if id == "barbarian" {
					return parentClass, nil
				}
				return nil, nil
			},
			GetSubclassByIDFunc: func(_ context.Context, classID, subclassID string) (*Subclass, error) {
				if classID == "barbarian" && subclassID == "berserker" {
					return expectedSubclass, nil
				}
				return nil, nil
			},
		}

		service := NewService(repo, logger)

		result, err := service.GetSubclass(ctx, "barbarian", "berserker")

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Slug != "berserker" {
			t.Errorf("expected slug 'berserker', got '%s'", result.Slug)
		}
		if result.Name != "Berserker" {
			t.Errorf("expected name 'Berserker', got '%s'", result.Name)
		}
	})

	t.Run("parent class not found", func(t *testing.T) {
		repo := &MockRepository{
			GetByIDFunc: func(_ context.Context, _ string) (*Class, error) {
				return nil, nil
			},
		}

		service := NewService(repo, logger)

		_, err := service.GetSubclass(ctx, "nonexistent", "berserker")

		if err == nil {
			t.Fatal("expected error, got nil")
		}
		var appErr *shared.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %T", err)
		}
		if appErr.HTTPStatus != 404 {
			t.Errorf("expected status 404, got %d", appErr.HTTPStatus)
		}
	})

	t.Run("subclass not found", func(t *testing.T) {
		parentClass := &Class{Slug: "barbarian", Name: "Barbarian"}

		repo := &MockRepository{
			GetByIDFunc: func(_ context.Context, _ string) (*Class, error) {
				return parentClass, nil
			},
			GetSubclassByIDFunc: func(_ context.Context, _, _ string) (*Subclass, error) {
				return nil, nil
			},
		}

		service := NewService(repo, logger)

		_, err := service.GetSubclass(ctx, "barbarian", "nonexistent")

		if err == nil {
			t.Fatal("expected error, got nil")
		}
		var appErr *shared.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %T", err)
		}
		if appErr.HTTPStatus != 404 {
			t.Errorf("expected status 404, got %d", appErr.HTTPStatus)
		}
	})

	t.Run("repository error on get parent", func(t *testing.T) {
		repo := &MockRepository{
			GetByIDFunc: func(_ context.Context, _ string) (*Class, error) {
				return nil, errors.New("database error")
			},
		}

		service := NewService(repo, logger)

		_, err := service.GetSubclass(ctx, "barbarian", "berserker")

		if err == nil {
			t.Fatal("expected error, got nil")
		}
		var appErr *shared.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %T", err)
		}
		if appErr.HTTPStatus != 500 {
			t.Errorf("expected status 500, got %d", appErr.HTTPStatus)
		}
	})

	t.Run("repository error on get subclass", func(t *testing.T) {
		parentClass := &Class{Slug: "barbarian", Name: "Barbarian"}

		repo := &MockRepository{
			GetByIDFunc: func(_ context.Context, _ string) (*Class, error) {
				return parentClass, nil
			},
			GetSubclassByIDFunc: func(_ context.Context, _, _ string) (*Subclass, error) {
				return nil, errors.New("database error")
			},
		}

		service := NewService(repo, logger)

		_, err := service.GetSubclass(ctx, "barbarian", "berserker")

		if err == nil {
			t.Fatal("expected error, got nil")
		}
		var appErr *shared.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %T", err)
		}
		if appErr.HTTPStatus != 500 {
			t.Errorf("expected status 500, got %d", appErr.HTTPStatus)
		}
	})
}

func TestService_ClassLevelEventsPreserveSpellSlots(t *testing.T) {
	count := 0
	spells := &LevelSpellcasting{CantripsKnown: &count, Slots: []int{2, 0, 0, 0, 0}}
	service := NewService(&MockRepository{
		GetByIDFunc: func(_ context.Context, id string) (*Class, error) { return &Class{Slug: id}, nil },
		LoadClassProgressionFunc: func(_ context.Context, id string) (ClassProgressionSource, error) {
			return ClassProgressionSource{Levels: []LevelReferences{{Number: 1, ProficiencyBonus: 2, Spellcasting: spells}}}, nil
		},
	}, newTestLogger())
	class, err := service.GetClassDetail(t.Context(), "paladin", "it")
	if err != nil {
		t.Fatal(err)
	}
	event := class.Events[len(class.Events)-1]
	if event.ProficiencyBonus != 2 || !reflect.DeepEqual(event.Spellcasting, spells) {
		t.Errorf("wrong class-level event %+v", event)
	}
}
