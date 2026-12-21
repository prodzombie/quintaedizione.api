package catalogv2

import (
	"context"
	"github.com/go-chi/chi/v5"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformhttp "github.com/prodzombie/quintaedizione.api/internal/platform/http"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestListCursorAndBatchIdentity(t *testing.T) {
	rows := []Record{
		{Kind: "spells", Slug: "light", Language: "en", Data: map[string]any{"slug": "light", "name": "Light", "level": float64(0), "concentration": false}},
		{Kind: "spells", Slug: "darkness", Language: "en", Data: map[string]any{"slug": "darkness", "name": "Darkness", "level": float64(2), "concentration": true}},
		{Kind: "weapon-properties", Slug: "light", Language: "en", Data: map[string]any{"slug": "light", "name": "Light"}},
	}
	s := New("5e", func(context.Context) ([]Record, error) { return rows, nil }, nil)
	ctx := context.Background()
	list, err := s.List(ctx, &pb.ListRequest{Kind: "spells", PageSize: 1})
	if err != nil || len(list.GetItems()) != 1 || list.GetNextPageToken() == "" {
		t.Fatalf("first page = %v, %v", list, err)
	}
	_, err = s.List(ctx, &pb.ListRequest{Kind: "weapon-properties", PageToken: list.GetNextPageToken()})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("wrong scope = %v", err)
	}
	batch, err := s.BatchGet(ctx, &pb.BatchGetRequest{References: []*pb.Reference{{Kind: "spells", Slug: "light"}, {Kind: "weapon-properties", Slug: "light"}, {Kind: "spells", Slug: "missing"}}})
	if err != nil || len(batch.GetItems()) != 3 || !batch.GetItems()[2].GetMissing() {
		t.Fatalf("batch = %v, %v", batch, err)
	}
	if batch.GetItems()[0].GetResource().GetData().GetFields()["level"].AsInterface() != float64(0) || batch.GetItems()[1].GetResource().GetReference().GetKind() != "weapon-properties" {
		t.Fatal("lost typed identity or zero")
	}
}

func TestHTTPAndGRPCShareSnapshotAndFilters(t *testing.T) {
	rows := []Record{
		{Kind: "spells", Slug: "light", Language: "en", Data: map[string]any{"slug": "light", "name": "Light", "level": 0.0, "concentration": false}},
		{Kind: "spells", Slug: "light", Language: "it", Data: map[string]any{"slug": "light", "name": "Luce", "level": 0.0, "concentration": false}},
		{Kind: "spells", Slug: "darkness", Language: "it", Data: map[string]any{"slug": "darkness", "name": "Oscurità", "level": 2.0, "concentration": true}},
		{Kind: "rules", Slug: "combat", Language: "it", Data: map[string]any{"name": "Combattimento", "desc": "[Luce](spells:light)"}},
	}
	srv := New("5e", func(context.Context) ([]Record, error) { return rows, nil }, nil)
	server := platformgrpc.NewServer("secret")
	pb.RegisterCatalogServiceServer(server, srv)
	listener := bufconn.Listen(1 << 20)
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///catalog", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	c := pb.NewCatalogServiceClient(conn)
	ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("accept-language", "it", "x-api-key", "secret"))
	router := chi.NewRouter()
	router.Use(platformhttp.CatalogLanguage)
	srv.MountHTTP(router)
	doc, info := &pb.GetResponse{}, &pb.GetCatalogInfoResponse{}
	for _, tc := range []struct {
		path   string
		result proto.Message
		get    func() (proto.Message, error)
	}{
		{"/catalog/spells?level=0&concentration=false", &pb.ListResponse{}, func() (proto.Message, error) {
			return c.List(ctx, &pb.ListRequest{Kind: "spells", Filters: &pb.Filters{Level: []int32{0}, Concentration: []bool{false}}})
		}},
		{"/catalog/rules/combat/related", &pb.ListRelatedResponse{}, func() (proto.Message, error) {
			return c.ListRelated(ctx, &pb.ListRelatedRequest{Reference: &pb.Reference{Kind: "rules", Slug: "combat"}})
		}},
		{"/catalog/spells/light", doc, func() (proto.Message, error) {
			return c.Get(ctx, &pb.GetRequest{Reference: &pb.Reference{Kind: "spells", Slug: "light"}})
		}},
		{"/catalog:info", info, func() (proto.Message, error) { return c.GetCatalogInfo(ctx, &pb.GetCatalogInfoRequest{}) }},
		{"/catalog:searchDocuments", &pb.ListSearchDocumentsResponse{}, func() (proto.Message, error) { return c.ListSearchDocuments(ctx, &pb.ListSearchDocumentsRequest{}) }},
		{"/catalog:search?q=light", &pb.SearchResponse{}, func() (proto.Message, error) { return c.Search(ctx, &pb.SearchRequest{Query: "light"}) }},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("Accept-Language", "it")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("HTTP %d: %s", w.Code, w.Body.String())
			}
			if err := protojson.Unmarshal(w.Body.Bytes(), tc.result); err != nil {
				t.Fatal(err)
			}
			got, err := tc.get()
			if err != nil || !proto.Equal(got, tc.result) {
				t.Fatalf("gRPC %v (%v), HTTP %v", got, err, tc.result)
			}
		})
	}
	if doc.GetRevision() != info.GetRevision() || doc.GetResource().GetName() != "Luce" {
		t.Fatalf("snapshot: %v %v", doc, err)
	}
}

func TestContainerContentsResolveToEquipment(t *testing.T) {
	rows := []Record{
		{Kind: "equipment", Slug: "pack", Language: "en", Data: map[string]any{"slug": "pack", "contents": []any{map[string]any{"item": map[string]any{"slug": "rope"}}}}},
		{Kind: "equipment", Slug: "rope", Language: "en", Data: map[string]any{"slug": "rope"}},
	}
	s := New("5e", func(context.Context) ([]Record, error) { return rows, nil }, nil)
	related, err := s.ListRelated(t.Context(), &pb.ListRelatedRequest{Reference: &pb.Reference{Kind: "equipment", Slug: "pack"}})
	if err != nil || len(related.GetItems()) != 1 || related.GetItems()[0].GetTarget().GetSlug() != "rope" {
		t.Fatalf("related: %v %v", related, err)
	}
}

func TestCatalogRevisionIncludesTypedDetails(t *testing.T) {
	name := "First"
	load := func(context.Context) ([]Record, error) {
		return []Record{{Kind: "traits", Slug: "alert", Language: "en", Data: map[string]any{"slug": "alert"}}}, nil
	}
	detail := func(_ context.Context, r *pb.CatalogResource) error { r.GetTrait().Name = name; return nil }
	s := New("5e", load, detail)
	info, err := s.GetCatalogInfo(t.Context(), &pb.GetCatalogInfoRequest{})
	if err != nil {
		t.Fatal(err)
	}
	name = "Second"
	req := &pb.GetRequest{Reference: &pb.Reference{Kind: "traits", Slug: "alert"}}
	first, err := s.Get(t.Context(), req)
	if err != nil || first.GetRevision() != info.Revision || first.GetResource().GetTrait().GetName() != "First" {
		t.Fatalf("old revision = %v, %v", first, err)
	}
	second, err := New("5e", load, detail).Get(t.Context(), req)
	if err != nil || second.GetRevision() == info.Revision {
		t.Fatalf("new revision = %v, %v", second, err)
	}
}

func TestLevelNameUsesTranslatedOwner(t *testing.T) {
	r := Record{Kind: "levels", Slug: "evocation-10", Data: map[string]any{"class": map[string]any{"name": "Mago"}, "subclass": map[string]any{"name": "Invocazione"}, "level": 10.0}}
	if got := recordName(r); got != "Invocazione 10" {
		t.Fatal(got)
	}
}
