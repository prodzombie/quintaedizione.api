package outbound

import (
	"context"
	"errors"
	"fmt"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/magicitems"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type MongoRepository struct {
	collection *mongo.Collection
	edition    string
}

var _ magicitems.Repository = (*MongoRepository)(nil)

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{collection: db.Collection("magic-items"), edition: edition}
}

func (r *MongoRepository) GetByID(ctx context.Context, slug string) (*magicitems.MagicItem, error) {
	key := platformmongo.DocumentKey{Edition: r.edition, Language: cataloglanguage.FromContext(ctx), Slug: slug}
	var record platformmongo.Envelope[mongoMagicItem]
	err := r.collection.FindOne(ctx, key).Decode(&record)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get magic item %q from MongoDB: %w", slug, err)
	}

	variants := make([]magicitems.Reference, 0, len(record.Data.Variants))
	for _, reference := range record.Data.Variants {
		variants = append(variants, reference.toDomain())
	}
	result := magicitems.MagicItem{
		Slug:              record.Slug,
		Name:              record.Data.Name,
		Description:       record.Data.Description,
		EquipmentCategory: record.Data.EquipmentCategory.toDomain(),
		Rarity:            magicitems.Rarity{Name: record.Data.Rarity.Name},
		Variants:          magicitems.Variants{IsVariant: record.Data.Variant, Entries: variants},
		Image:             record.Data.Image,
		LimitedTo:         record.Data.LimitedTo,
	}
	if record.Data.Attunement != nil {
		result.Attunement = &magicitems.Attunement{Required: *record.Data.Attunement}
		if result.Attunement.Required {
			result.Attunement.Restriction = result.LimitedTo
			result.LimitedTo = nil
		}
	}
	return &result, nil
}

type mongoReference struct {
	Slug string `bson:"slug"`
	Name string `bson:"name"`
}

func (r mongoReference) toDomain() magicitems.Reference {
	return magicitems.Reference{Slug: r.Slug, Name: r.Name}
}

type mongoMagicItem struct {
	Name              string         `bson:"name"`
	Description       []string       `bson:"desc"`
	EquipmentCategory mongoReference `bson:"equipment_category"`
	Rarity            struct {
		Name string `bson:"name"`
	} `bson:"rarity"`
	Variant    bool             `bson:"variant"`
	Variants   []mongoReference `bson:"variants"`
	Image      *string          `bson:"image"`
	Attunement *bool            `bson:"attunement"`
	LimitedTo  *string          `bson:"limited-to"`
}
