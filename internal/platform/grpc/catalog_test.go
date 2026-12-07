package grpc

import (
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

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
