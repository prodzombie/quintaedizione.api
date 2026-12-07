package grpc

import (
	"context"
	"errors"
	"net/http"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ReadError(err error, resource, slug string) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return status.FromContextError(err).Err()
	}
	var appErr *shared.AppError
	if errors.As(err, &appErr) {
		switch appErr.HTTPStatus {
		case http.StatusNotFound:
			return status.Errorf(codes.NotFound, "%s %q not found", resource, slug)
		case http.StatusBadRequest:
			for _, problem := range appErr.Response.Errors {
				if problem.Detail != "" {
					return status.Error(codes.InvalidArgument, problem.Detail)
				}
			}
			return status.Error(codes.InvalidArgument, "invalid request")
		}
	}
	return status.Errorf(codes.Internal, "could not read %s", resource)
}

func ValidateSlug(slug string) error {
	if err := shared.ValidateID("slug", slug); err != nil {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	return nil
}
