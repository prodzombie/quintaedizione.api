package inbound

import (
	"context"
	"errors"
	"net/url"
	"testing"

	equipmentv1 "github.com/prodzombie/quintaedizione.api/api/proto/equipment/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestListEquipmentReportsReaderFailure(t *testing.T) {
	read := func(context.Context, int32, string, url.Values) ([]platformmongo.Summary, string, error) {
		return nil, "", errors.New("read failed")
	}
	_, err := NewGRPCHandler(nil, read).ListEquipment(t.Context(), &equipmentv1.ListEquipmentRequest{})
	if status.Code(err) != codes.Internal {
		t.Fatalf("got %v, want Internal", err)
	}
}
