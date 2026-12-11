package inbound

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	classesv1 "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type classGetter interface {
	GetClassDetail(context.Context, string, string) (*classes.Class, error)
	GetSubclass(context.Context, string, string) (*classes.Subclass, error)
	GetClass(ctx context.Context, id string) (*classes.Class, error)
}

type GRPCHandler struct {
	listSubclasses platformgrpc.PageReader
	listClasses    platformgrpc.PageReader
	classesv1.UnimplementedClassesServiceServer
	service classGetter
}

func NewGRPCHandler(service classGetter, listClasses, listSubclasses platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, listClasses: listClasses, listSubclasses: listSubclasses}
}

func (h *GRPCHandler) GetClass(ctx context.Context, request *classesv1.GetClassRequest) (*classesv1.GetClassResponse, error) {
	slug := request.GetSlug()
	if err := shared.ValidateID("slug", slug); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	record, err := h.service.GetClassDetail(ctx, slug, cataloglanguage.FromContext(ctx))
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

	class := &classesv1.Class{}
	if err := platformgrpc.DecodeDetail(classDetail(*record), class); err != nil {
		return nil, platformgrpc.ReadError(err, "class", slug)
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
	detail := &classesv1.Subclass{}
	if err := platformgrpc.DecodeDetail(subclassDetail(*record), detail); err != nil {
		return nil, platformgrpc.ReadError(err, "subclass", req.GetSlug())
	}

	return &classesv1.GetSubclassResponse{Subclass: detail}, nil
}

func (h *GRPCHandler) ListClasses(ctx context.Context, req *classesv1.ListClassesRequest) (*classesv1.ListClassesResponse, error) {

	records, next, err := h.listClasses(ctx, req.GetPageSize(), req.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "classes", "")
	}
	response := &classesv1.ListClassesResponse{NextPageToken: next}
	for _, record := range records {
		response.Items = append(response.Items, &classesv1.Summary{Slug: record.Slug, Name: record.Name})
	}
	return response, nil
}

func (h *GRPCHandler) ListSubclasses(ctx context.Context, req *classesv1.ListSubclassesRequest) (*classesv1.ListSubclassesResponse, error) {
	slug := req.GetClassSlug()
	if err := platformgrpc.ValidateSlug(slug); err != nil {
		return nil, err
	}
	if _, err := h.service.GetClass(ctx, slug); err != nil {
		return nil, platformgrpc.ReadError(err, "class", slug)
	}
	records, next, err := h.listSubclasses(ctx, req.GetPageSize(), req.GetPageToken(), url.Values{"class_slug": {slug}})
	if err != nil {
		return nil, platformgrpc.ReadError(err, "subclasses", "")
	}
	response := &classesv1.ListSubclassesResponse{NextPageToken: next}
	for _, record := range records {
		response.Items = append(response.Items, &classesv1.Summary{Slug: record.Slug, Name: record.Name})
	}
	return response, nil
}
