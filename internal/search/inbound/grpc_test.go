package inbound

import (
	"context"
	"net"
	"testing"

	searchv1 "github.com/prodzombie/quintaedizione.api/api/proto/search/v1"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	"github.com/prodzombie/quintaedizione.api/internal/search"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

type finderFunc func(context.Context, string) ([]search.Result, error)

func (f finderFunc) Find(ctx context.Context, fragment string) ([]search.Result, error) {
	return f(ctx, fragment)
}

func TestRegisteredSearchRPCUsesRequestedLanguage(t *testing.T) {
	service := finderFunc(func(ctx context.Context, fragment string) ([]search.Result, error) {
		if fragment != "uoc" {
			t.Fatalf("fragment = %q, want uoc", fragment)
		}
		if language := cataloglanguage.FromContext(ctx); language != "it" {
			t.Fatalf("search language = %q, want it", language)
		}
		return []search.Result{{
			Entry:   search.Entry{Type: "spells", ID: "palla-di-fuoco", Name: "Palla di fuoco"},
			Excerpt: []search.Segment{{Text: "Una sfera di fu"}, {Text: "uoc", Match: true}, {Text: "o."}},
		}}, nil
	})
	server := platformgrpc.NewServer("")
	searchv1.RegisterSearchServiceServer(server, NewGRPCHandler(service))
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

	ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("accept-language", "it"))
	response, err := searchv1.NewSearchServiceClient(connection).Search(ctx, &searchv1.SearchRequest{Query: "uoc"})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetResourceType() != "spells" || items[0].GetSlug() != "palla-di-fuoco" || items[0].GetName() != "Palla di fuoco" {
		t.Fatalf("search response = %v, want the localized spell", response)
	}
	if items[0].GetExcerptBefore() != "Una sfera di fu" || items[0].GetExcerptMatch() != "uoc" || items[0].GetExcerptAfter() != "o." {
		t.Fatalf("excerpt = %q / %q / %q, want source segments", items[0].GetExcerptBefore(), items[0].GetExcerptMatch(), items[0].GetExcerptAfter())
	}
}

func TestD01ListsItalianReferenceForConfiguredEdition(t *testing.T) {
	service := finderAndLister{
		finderFunc: func(context.Context, string) ([]search.Result, error) { return nil, nil },
		list: func(ctx context.Context, token string, size int32) ([]search.Entry, string, string, error) {
			if token != "" || size != 20 {
				t.Fatalf("list token/size = %q/%d", token, size)
			}
			if language := cataloglanguage.FromContext(ctx); language != "it" {
				t.Fatalf("list language = %q, want it", language)
			}
			return []search.Entry{{Type: "spells", ID: "palla-di-fuoco", Name: "Palla di fuoco"}}, "revision-1", "", nil
		},
	}
	server := platformgrpc.NewServer("")
	searchv1.RegisterSearchServiceServer(server, NewGRPCHandler(service))
	listener := bufconn.Listen(1 << 20)
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { server.Stop(); _ = listener.Close() })
	connection, err := grpc.NewClient("passthrough:///search", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("accept-language", "it"))
	response, err := searchv1.NewSearchServiceClient(connection).ListSearchDocuments(ctx, &searchv1.ListSearchDocumentsRequest{PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(response.GetItems()) != 1 || response.GetItems()[0].GetName() != "Palla di fuoco" || response.GetRevision() != "revision-1" {
		t.Fatalf("list response = %v", response)
	}
}

type finderAndLister struct {
	finderFunc
	list func(context.Context, string, int32) ([]search.Entry, string, string, error)
}

func (s finderAndLister) ListSearchDocuments(ctx context.Context, token string, size int32) ([]search.Entry, string, string, error) {
	return s.list(ctx, token, size)
}
