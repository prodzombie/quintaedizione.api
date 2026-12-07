package inbound

import (
	"context"
	"errors"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	classesv1 "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type classGetter interface {
	ListSubclasses(context.Context, string, shared.ListFilter) ([]classes.Subclass, int, error)
	ListClasses(context.Context, classes.ClassesListFilter) ([]classes.Class, bool, error)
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
	if err := platformgrpc.ValidateSlug(req.GetClassSlug()); err != nil {
		return nil, err
	}
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetSubclass(ctx, req.GetClassSlug(), req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "subclass", req.GetSlug())
	}
	detail := &classesv1.Subclass{Slug: record.Slug, Name: record.Name, Flavor: record.Flavor}

	return &classesv1.GetSubclassResponse{Subclass: detail}, nil
}

func (h *GRPCHandler) ListClasses(ctx context.Context, req *classesv1.ListClassesRequest) (*classesv1.ListClassesResponse, error) {
	filter := classes.ClassesListFilter{ListFilter: shared.ListFilter{Limit: shared.DefaultLimit}}
	response := &classesv1.ListClassesResponse{}
	for {
		records, more, err := h.service.ListClasses(ctx, filter)
		if err != nil {
			return nil, platformgrpc.ReadError(err, "classes", "")
		}
		for _, record := range records {
			response.Items = append(response.Items, &classesv1.Summary{Slug: record.Slug, Name: record.Name})
		}
		if !more {
			return response, nil
		}
		last := records[len(records)-1]
		filter.After = &classes.ClassesPosition{Name: last.Name, ID: last.Slug}
	}
}

func (h *GRPCHandler) ListSubclasses(ctx context.Context, req *classesv1.ListSubclassesRequest) (*classesv1.ListSubclassesResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetClassSlug()); err != nil {
		return nil, err
	}
	records, _, err := h.service.ListSubclasses(ctx, req.GetClassSlug(), shared.ListFilter{})
	if err != nil {
		return nil, platformgrpc.ReadError(err, "class", req.GetClassSlug())
	}
	response := &classesv1.ListSubclassesResponse{}
	for _, record := range records {
		response.Items = append(response.Items, &classesv1.Summary{Slug: record.Slug, Name: record.Name})
	}
	return response, nil
}
