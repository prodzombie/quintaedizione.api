//go:build e2e

package app

import (
	"context"
	"log/slog"
	"net"
	"testing"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"

	searchv1 "github.com/prodzombie/quintaedizione.api/api/proto/search/v1"
	"github.com/prodzombie/quintaedizione.api/internal/config"
	"github.com/prodzombie/quintaedizione.api/internal/testutil/sliceacceptance"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

func TestGRPCSearchUsesItalianCatalog(t *testing.T) {
	client := sliceacceptance.Connect(t)
	db := client.Database("search_grpc_test_" + uuid.NewString())
	t.Cleanup(func() { _ = db.Drop(t.Context()) })
	const slug = "palla-di-fuoco"
	_, err := db.Collection("spells").InsertOne(t.Context(), bson.M{
		"_id": uuid.NewString(), "edition": "5.5e", "language": "it", "slug": slug,
		"data": bson.M{"slug": slug, "name": "Palla di fuoco", "desc": "Scaglia una sfera di fuoco."},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Database: config.DatabaseConfig{Name: db.Name(), Edition: "5.5e"}}
	api := newApp(client, cfg, slog.Default())
	server := api.NewGRPCServer()
	listener := bufconn.Listen(1 << 20)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { server.Stop(); _ = listener.Close() })
	connection, err := grpc.NewClient("passthrough:///search", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
		return listener.Dial()
	}), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("accept-language", "it"))
	response, err := searchv1.NewSearchServiceClient(connection).Search(ctx, &searchv1.SearchRequest{Query: "uoc"})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != slug || items[0].GetName() != "Palla di fuoco" {
		t.Fatalf("Search(uoc) = %v, want the Italian spell", response)
	}
}
