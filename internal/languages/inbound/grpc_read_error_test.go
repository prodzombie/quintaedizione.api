package inbound

import (
	"context"
	"errors"
	"testing"

	languagesv1 "github.com/prodzombie/quintaedizione.api/api/proto/languages/v1"
	"github.com/prodzombie/quintaedizione.api/internal/languages"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetLanguageReportsLookupStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{shared.NewNotFoundError("language", "absent"), codes.NotFound},
		{shared.NewInternalError(context.Canceled), codes.Canceled},
		{shared.NewInternalError(context.DeadlineExceeded), codes.DeadlineExceeded},
		{errors.New("reader failure"), codes.Internal},
	} {
		t.Run(tc.want.String(), func(t *testing.T) {
			service := detailFunc(func(context.Context, string) (*languages.Language, error) { return nil, tc.err })
			handler := NewGRPCHandler(service, nil)
			_, err := handler.GetLanguage(t.Context(), &languagesv1.GetLanguageRequest{Slug: "absent"})
			if status.Code(err) != tc.want {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}
