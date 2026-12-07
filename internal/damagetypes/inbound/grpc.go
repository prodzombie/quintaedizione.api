package inbound

import (
	"context"

	damagetypesv1 "github.com/prodzombie/quintaedizione.api/api/proto/damagetypes/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
)

type GRPCHandler struct {
	damagetypesv1.UnimplementedDamageTypesServiceServer
	service Service
	list    platformgrpc.PageReader
}

func NewGRPCHandler(service Service, list platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListDamageTypes(ctx context.Context, request *damagetypesv1.ListDamageTypesRequest) (*damagetypesv1.ListDamageTypesResponse, error) {
	summaries, next, err := h.list(ctx, request.GetPageSize(), request.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "damagetypes", "")
	}
	response := &damagetypesv1.ListDamageTypesResponse{NextPageToken: next}
	for _, summary := range summaries {
		response.Items = append(response.Items, &damagetypesv1.DamageTypeSummary{Slug: summary.Slug, Name: summary.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetDamageType(ctx context.Context, request *damagetypesv1.GetDamageTypeRequest) (*damagetypesv1.GetDamageTypeResponse, error) {
	if err := platformgrpc.ValidateSlug(request.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetDamageType(ctx, request.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "damage type", request.GetSlug())
	}

	return &damagetypesv1.GetDamageTypeResponse{
		DamageType: &damagetypesv1.DamageType{
			Slug: record.Slug, Name: record.Name,
			Description: record.Text, DescriptionParagraphs: record.Paragraphs,
		},
	}, nil
}
