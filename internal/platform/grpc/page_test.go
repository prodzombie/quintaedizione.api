package grpc

import (
	"testing"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCatalogPageSize(t *testing.T) {
	for _, tc := range []struct {
		size int32
		want int
	}{{0, shared.DefaultLimit}, {1, 1}, {shared.MaxLimit + 1, shared.MaxLimit}, {-1, 0}} {
		got, err := pageLimit(tc.size)
		if got != tc.want || (err != nil) != (tc.size < 0) {
			t.Errorf("pageLimit(%d) = %d, %v", tc.size, got, err)
		}
		if err != nil && status.Code(ReadError(err, "spells", "")) != codes.InvalidArgument {
			t.Errorf("pageLimit(%d) returned %v, want invalid argument", tc.size, err)
		}
	}
}
