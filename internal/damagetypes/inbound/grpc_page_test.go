package inbound

import (
	"context"
	"net/url"
	"testing"

	damagetypesv1 "github.com/prodzombie/quintaedizione.api/api/proto/damagetypes/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListDamageTypesForwardsPageSize(t *testing.T) {
	read := func(_ context.Context, size int32, _ string, values url.Values) ([]platformmongo.Summary, string, error) {
		if size != 3 {
			t.Fatalf("page size = %d, want 3", size)
		}
		if len(values) != 0 {
			t.Fatalf("unexpected filters %v", values)
		}
		return nil, "", nil
	}
	_, err := NewGRPCHandler(nil, read).ListDamageTypes(t.Context(), &damagetypesv1.ListDamageTypesRequest{PageSize: 3})
	if err != nil {
		t.Fatal(err)
	}
}
