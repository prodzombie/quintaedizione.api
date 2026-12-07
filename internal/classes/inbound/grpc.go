package inbound

import (
	"context"
	"errors"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	classesv1 "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type classGetter interface {
	GetSubclass(context.Context, string, string) (*classes.Subclass, error)
	GetClass(ctx context.Context, id string) (*classes.Class, error)
}

type GRPCHandler struct {
	classesv1.UnimplementedClassesServiceServer
	service classGetter
}

func NewGRPCHandler(service classGetter) *GRPCHandler {
	return &GRPCHandler{service: service}
}

func (h *GRPCHandler) GetClass(ctx context.Context, request *classesv1.GetClassRequest) (*classesv1.GetClassResponse, error) {
	slug := request.GetSlug()
	if err := shared.ValidateID("slug", slug); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	record, err := h.service.GetClass(ctx, slug)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, status.FromContextError(err).Err()
		}
		var appErr *shared.AppError
		if errors.As(err, &appErr) && appErr.HTTPStatus == http.StatusNotFound {
			return nil, status.Errorf(codes.NotFound, "class %q not found", slug)
		}
		return nil, status.Error(codes.Internal, "could not read class")
	}

	class := &classesv1.Class{
		Slug:   record.Slug,
		Name:   record.Name,
		HitDie: int32(record.HitDie),
	}
	if record.Subclasses != nil {
		for _, reference := range *record.Subclasses {
			class.Subclasses = append(class.Subclasses, &classesv1.SubclassReference{
				Slug: reference.Slug, Name: reference.Name,
			})
		}
	}
	return &classesv1.GetClassResponse{Class: class}, nil
}

func (h *GRPCHandler) GetSubclass(ctx context.Context, req *classesv1.GetSubclassRequest) (*classesv1.GetSubclassResponse, error) {
	record, err := h.service.GetSubclass(ctx, req.GetClassSlug(), req.GetSlug())
	if err != nil {
		return nil, err
	}
	detail := &classesv1.Subclass{Slug: record.Slug, Name: record.Name, Flavor: record.Flavor}

	return &classesv1.GetSubclassResponse{Subclass: detail}, nil
}
