//go:build e2e

package app

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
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

type httpSearchBody struct {
	Items []struct {
		ResourceType string `json:"resource_type"`
		Slug         string `json:"slug"`
		Name         string `json:"name"`
		Excerpt      []struct {
			Text  string `json:"text"`
			Match bool   `json:"match"`
		} `json:"excerpt"`
	} `json:"items"`
}

func TestSearchAcceptanceAcrossHTTPAndGRPC(t *testing.T) {
	client := sliceacceptance.Connect(t)
	db := client.Database("search_acceptance_test_" + uuid.NewString())
	t.Cleanup(func() { _ = db.Drop(t.Context()) })
	seed := func(collection, edition, language, slug string, data bson.M) {
		t.Helper()
		_, err := db.Collection(collection).InsertOne(t.Context(), bson.M{
			"_id": uuid.NewString(), "edition": edition, "language": language, "slug": slug, "data": data,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	seed("spells", "5.5e", "it", "palla-di-fuoco", bson.M{
		"slug": "palla-di-fuoco", "name": "Palla di fuoco", "desc": "Scaglia una sfera di fuoco.",
	})
	seed("monsters", "5.5e", "it", "fire-elemental", bson.M{
		"slug": "fire-elemental", "name": "Elemental", "description": "Una creatura attraversa il fuoco.",
	})
	seed("spells", "5.5e", "it", "pie", bson.M{
		"slug": "pie", "name": "piè", "description": "Un termine accentato.",
	})
	seed("spells", "5.5e", "en", "palla-di-fuoco", bson.M{
		"slug": "palla-di-fuoco", "name": "Fireball", "description": "A sphere of flame.",
	})
	seed("monsters", "5e", "it", "edition-decoy", bson.M{
		"slug": "edition-decoy", "name": "Edition Decoy", "description": "An edition-only passage.",
	})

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
	grpcClient := searchv1.NewSearchServiceClient(connection)

	requestHTTP := func(query, language string) *httpSearchBody {
		t.Helper()
		path := "/v1/search?" + url.Values{"q": {query}}.Encode()
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("Accept-Language", language)
		response := httptest.NewRecorder()
		api.Router().ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d: %s", path, response.Code, response.Body.String())
		}
		var body httpSearchBody
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return &body
	}
	requestGRPC := func(query, language string) *searchv1.SearchResponse {
		t.Helper()
		ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("accept-language", language))
		response, err := grpcClient.Search(ctx, &searchv1.SearchRequest{Query: query})
		if err != nil {
			t.Fatalf("Search(%q, %q): %v", query, language, err)
		}
		return response
	}

	httpResults := requestHTTP("uoc", "it").Items
	grpcResults := requestGRPC("uoc", "it").GetItems()
	if len(httpResults) != 2 || len(grpcResults) != 2 {
		t.Fatalf("uoc results: HTTP %d, gRPC %d; want two", len(httpResults), len(grpcResults))
	}
	if httpResults[0].Slug != "palla-di-fuoco" || grpcResults[0].GetSlug() != "palla-di-fuoco" || httpResults[0].Name != "Palla di fuoco" || grpcResults[0].GetName() != "Palla di fuoco" {
		t.Fatalf("name match was not ranked first: HTTP %+v, gRPC %v", httpResults, grpcResults)
	}
	monsterHTTP, monsterGRPC := httpResults[1], grpcResults[1]
	if monsterHTTP.Slug != "fire-elemental" || monsterGRPC.GetSlug() != "fire-elemental" || len(monsterHTTP.Excerpt) != 3 {
		t.Fatalf("description result = HTTP %+v, gRPC %v", monsterHTTP, monsterGRPC)
	}
	if monsterHTTP.Excerpt[1].Text != "uoc" || !monsterHTTP.Excerpt[1].Match || monsterGRPC.GetExcerptMatch() != "uoc" {
		t.Fatalf("highlight = HTTP %+v, gRPC %q", monsterHTTP.Excerpt, monsterGRPC.GetExcerptMatch())
	}
	if monsterGRPC.GetExcerptBefore() != monsterHTTP.Excerpt[0].Text || monsterGRPC.GetExcerptAfter() != monsterHTTP.Excerpt[2].Text {
		t.Fatalf("excerpt differs by transport: HTTP %+v, gRPC %q/%q/%q", monsterHTTP.Excerpt, monsterGRPC.GetExcerptBefore(), monsterGRPC.GetExcerptMatch(), monsterGRPC.GetExcerptAfter())
	}

	for _, query := range []string{"", "p", "iè"} {
		if got := requestHTTP(query, "it").Items; len(got) != 0 {
			t.Errorf("HTTP Search(%q) returned %+v, want empty", query, got)
		}
		if got := requestGRPC(query, "it").GetItems(); len(got) != 0 {
			t.Errorf("gRPC Search(%q) returned %v, want empty", query, got)
		}
	}
	omittedRequest := httptest.NewRequest(http.MethodGet, "/v1/search", nil)
	omittedRequest.Header.Set("Accept-Language", "it")
	omittedResponse := httptest.NewRecorder()
	api.Router().ServeHTTP(omittedResponse, omittedRequest)
	var omittedBody httpSearchBody
	if omittedResponse.Code != http.StatusOK || json.Unmarshal(omittedResponse.Body.Bytes(), &omittedBody) != nil || len(omittedBody.Items) != 0 {
		t.Errorf("HTTP search without q = %d %s, want HTTP 200 with no items", omittedResponse.Code, omittedResponse.Body.String())
	}
	if got := requestHTTP("piè", "it").Items; len(got) != 1 || got[0].Slug != "pie" {
		t.Errorf("HTTP Search(pie) = %+v, want the accented spell", got)
	}
	if got := requestGRPC("piè", "it").GetItems(); len(got) != 1 || got[0].GetSlug() != "pie" {
		t.Errorf("gRPC Search(pie) = %v, want the accented spell", got)
	}
	if got := requestHTTP("uoc", "en").Items; len(got) != 0 {
		t.Errorf("English HTTP search = %+v, want no Italian hits", got)
	}
	if got := requestGRPC("uoc", "en").GetItems(); len(got) != 0 {
		t.Errorf("English gRPC search = %v, want no Italian hits", got)
	}
	if got := requestHTTP("only", "it").Items; len(got) != 0 {
		t.Errorf("5.5e HTTP search = %+v, want no 5e-only hits", got)
	}
	if got := requestGRPC("only", "it").GetItems(); len(got) != 0 {
		t.Errorf("5.5e gRPC search = %v, want no 5e-only hits", got)
	}

	for _, path := range []string{"/v1/spells/palla-di-fuoco", "/v1/monsters/fire-elemental", "/v1/spells/pie"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("Accept-Language", "it")
		response := httptest.NewRecorder()
		api.Router().ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Errorf("detail GET %s returned %d: %s", path, response.Code, response.Body.String())
		}
	}
}
