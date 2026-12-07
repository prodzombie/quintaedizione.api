package grpc

import (
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ValidateSlug(slug string) error {
	if err := shared.ValidateID("slug", slug); err != nil {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	return nil
}
