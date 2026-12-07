package inbound

import (
	"context"
	"errors"
	"testing"

	damagetypesv1 "github.com/prodzombie/quintaedizione.api/api/proto/damagetypes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/damagetypes"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetDamageTypeReportsLookupStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{shared.NewNotFoundError("damage type", "absent"), codes.NotFound},
		{shared.NewInternalError(context.Canceled), codes.Canceled},
		{shared.NewInternalError(context.DeadlineExceeded), codes.DeadlineExceeded},
		{errors.New("reader failure"), codes.Internal},
	} {
		t.Run(tc.want.String(), func(t *testing.T) {
			service := detailFunc(func(context.Context, string) (*damagetypes.DamageType, error) { return nil, tc.err })
			handler := NewGRPCHandler(service, nil)
			_, err := handler.GetDamageType(t.Context(), &damagetypesv1.GetDamageTypeRequest{Slug: "absent"})
			if status.Code(err) != tc.want {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}
