package grpc

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestReadError(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{context.Canceled, codes.Canceled},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{shared.NewNotFoundError("spell", "light"), codes.NotFound},
		{shared.NewBadRequestError("invalid page token", nil), codes.InvalidArgument},
		{&shared.AppError{HTTPStatus: 400}, codes.InvalidArgument},
		{errors.New("private database error"), codes.Internal},
	} {
		result := status.Convert(ReadError(fmt.Errorf("reading: %w", tc.err), "spell", "light"))
		if result.Code() != tc.want {
			t.Errorf("%v mapped to %v, want %v", tc.err, result, tc.want)
		}
		if tc.want == codes.Internal && result.Message() != "could not read spell" {
			t.Errorf("internal error message = %q", result.Message())
		}
	}
}

func TestValidateSlug(t *testing.T) {
	for _, tc := range []struct {
		slug string
		want codes.Code
	}{{"", codes.InvalidArgument}, {"fire-ball", codes.OK}} {
		if got := status.Code(ValidateSlug(tc.slug)); got != tc.want {
			t.Errorf("ValidateSlug(%q) code = %v, want %v", tc.slug, got, tc.want)
		}
	}
}
