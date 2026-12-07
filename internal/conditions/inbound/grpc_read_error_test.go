package inbound

import (
	"context"
	"errors"
	"testing"

	conditionsv1 "github.com/prodzombie/quintaedizione.api/api/proto/conditions/v1"
	"github.com/prodzombie/quintaedizione.api/internal/conditions"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetConditionReportsLookupStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{shared.NewNotFoundError("condition", "absent"), codes.NotFound},
		{shared.NewInternalError(context.Canceled), codes.Canceled},
		{shared.NewInternalError(context.DeadlineExceeded), codes.DeadlineExceeded},
		{errors.New("reader failure"), codes.Internal},
	} {
		t.Run(tc.want.String(), func(t *testing.T) {
			service := detailFunc(func(context.Context, string) (*conditions.Condition, error) { return nil, tc.err })
			handler := NewGRPCHandler(service, nil)
			_, err := handler.GetCondition(t.Context(), &conditionsv1.GetConditionRequest{Slug: "absent"})
			if status.Code(err) != tc.want {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}
