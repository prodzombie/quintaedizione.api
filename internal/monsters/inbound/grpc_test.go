package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	"github.com/prodzombie/quintaedizione.api/internal/monsters"
)

type detailFunc func(context.Context, string) (*monsters.Monster, error)

func (f detailFunc) GetDetail(ctx context.Context, slug string) (*monsters.Monster, error) {
	return f(ctx, slug)
}

func TestGetMonster(t *testing.T) {
	ctx := t.Context()
	handler := &GRPCHandler{service: detailFunc(func(got context.Context, slug string) (*monsters.Monster, error) {
		if got != ctx || slug != "aboleth" {
			t.Fatalf("unexpected lookup context or slug %q", slug)
		}
		return &monsters.Monster{"slug": "aboleth", "name": "Aboleth", "size": "Large"}, nil
	})}
	resp, err := handler.GetMonster(ctx, &pb.GetMonsterRequest{Slug: "aboleth"})
	if err != nil {
		t.Fatal(err)
	}
	detail := resp.GetMonster()
	if detail.GetSlug() != "aboleth" || detail.GetName() != "Aboleth" || detail.GetSize() != "Large" {
		t.Fatalf("GetMonster = %v, want Aboleth with size %q", detail, "Large")
	}
}
