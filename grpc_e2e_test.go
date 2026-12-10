//go:build e2e

package e2e_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	classesv1 "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/app"
	"github.com/prodzombie/quintaedizione.api/internal/config"
	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthv1 "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestE2E_GRPCGetClass(t *testing.T) {
	api.clearCollections(t)
	const subclass = "path-of-the-berserker"
	api.insertDocument(t, "classes", "barbarian", bson.M{
		"slug": "barbarian", "name": "Barbarian", "hit_die": 12,
		"subclasses": bson.A{bson.M{
			"slug": subclass, "name": "Path of the Berserker",
		}},
	})

	authenticated, connection := newCatalogGRPCClient(t)
	ctx := t.Context()
	health, err := healthv1.NewHealthClient(connection).Check(ctx, &healthv1.HealthCheckRequest{})
	if err != nil || health.GetStatus() != healthv1.HealthCheckResponse_SERVING {
		t.Fatalf("health check = %v, %v, want SERVING", health, err)
	}

	client := classesv1.NewClassesServiceClient(connection)
	request := &classesv1.GetClassRequest{Slug: "barbarian"}
	if _, err := client.GetClass(ctx, request); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("without API key: got %v, want Unauthenticated", err)
	}
	response, err := client.GetClass(authenticated, request)
	if err != nil {
		t.Fatal(err)
	}
	class := response.GetClass()
	if class.GetSlug() != "barbarian" || class.GetName() != "Barbarian" || class.GetHitDie() != 12 {
		t.Fatalf("GetClass returned %v, want Barbarian with hit die 12", class)
	}
	refs := class.GetSubclasses()
	if len(refs) != 1 || refs[0].GetSlug() != subclass || refs[0].GetName() != "Path of the Berserker" ||
		refs[0].GetUrl() != "" {
		t.Fatalf("GetClass subclass references = %v, want %q", refs, subclass)
	}
	if _, err := client.GetClass(authenticated, &classesv1.GetClassRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Errorf("empty slug: got %v, want InvalidArgument", err)
	}
	if _, err := client.GetClass(authenticated, &classesv1.GetClassRequest{Slug: "missing"}); status.Code(err) != codes.NotFound {
		t.Errorf("missing class: got %v, want NotFound", err)
	}
}

func newCatalogGRPCClient(t *testing.T) (context.Context, *grpc.ClientConn) {
	t.Helper()
	return newCatalogGRPCClientForEdition(t, testEdition)
}

func newCatalogGRPCClientForEdition(t *testing.T, edition string) (context.Context, *grpc.ClientConn) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	endpoint, err := api.container.Endpoint(ctx, "mongodb")
	if err != nil {
		t.Fatal(err)
	}
	const apiKey = "grpc-e2e-key"
	application, err := app.New(&config.Config{
		Version:  "dev",
		APIKey:   apiKey,
		Database: config.DatabaseConfig{URI: endpoint, Name: api.db.Name(), Edition: edition},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = application.Close() })

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	server := application.NewGRPCServer()
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(ctx)
		if err := <-stopped; err != nil {
			t.Errorf("gRPC server stopped with error: %v", err)
		}
	})

	connection, err := grpc.NewClient(listener.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })

	return metadata.AppendToOutgoingContext(ctx, "x-api-key", apiKey), connection
}

func TestGRPCCatalogLanguage(t *testing.T) {
	api.clearCollections(t)
	for lang, name := range map[string]string{"en": "Wizard", "it": "Mago"} {
		api.insertLocalizedDocument(t, "classes", "wizard", lang, bson.M{"slug": "wizard", "name": name})
	}
	ctx, conn := newCatalogGRPCClient(t)
	client := classesv1.NewClassesServiceClient(conn)
	for _, tc := range []struct{ header, want string }{{"en;q=0.4,it-IT", "Mago"}, {"fr", "Wizard"}, {"it", "Mago"}} {
		request := metadata.AppendToOutgoingContext(ctx, "accept-language", tc.header)
		list, err := client.ListClasses(request, &classesv1.ListClassesRequest{})
		if err != nil || len(list.GetItems()) != 1 || list.GetItems()[0].GetName() != tc.want {
			t.Fatalf("ListClasses(%q) = %v, %v", tc.header, list, err)
		}
		detail, err := client.GetClass(request, &classesv1.GetClassRequest{Slug: "wizard"})
		if err != nil || detail.GetClass().GetName() != tc.want {
			t.Fatalf("GetClass(%q) = %v, %v", tc.header, detail, err)
		}
	}
}

func TestGRPCSubclassUsesLocalizedParentAndChild(t *testing.T) {
	api.clearCollections(t)
	api.insertLocalizedDocument(t, "classes", "wizard", "it", bson.M{"slug": "wizard", "name": "Mago"})
	api.insertLocalizedDocument(t, "subclasses", "evoker", "it", bson.M{
		"slug": "evoker", "name": "Invocatore", "class": bson.M{"slug": "wizard"},
	})
	ctx, conn := newCatalogGRPCClient(t)
	ctx = metadata.AppendToOutgoingContext(ctx, "accept-language", "it")
	client := classesv1.NewClassesServiceClient(conn)
	detail, err := client.GetSubclass(ctx, &classesv1.GetSubclassRequest{ClassSlug: "wizard", Slug: "evoker"})
	if err != nil || detail.GetSubclass().GetName() != "Invocatore" {
		t.Fatalf("GetSubclass = %v, %v", detail, err)
	}
}
