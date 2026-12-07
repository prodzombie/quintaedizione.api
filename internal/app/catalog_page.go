package app

import (
	"context"
	"net/url"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

func catalogPageReader(collection *mongo.Collection, edition string, parse platformmongo.ListPredicate) platformgrpc.PageReader {
	return platformgrpc.NewPageReader(collection.Name(), edition, func(ctx context.Context, page shared.CursorListFilter, args url.Values) ([]platformmongo.Summary, bool, error) {
		var predicate bson.D
		if parse != nil {
			var err error
			predicate, err = parse(args)
			if err != nil {
				return nil, false, shared.NewBadRequestError(err.Error(), err)
			}
		}
		return platformmongo.ListSummaries(ctx, collection, edition, page, predicate)
	})
}
