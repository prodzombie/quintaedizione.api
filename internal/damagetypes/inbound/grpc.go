package inbound

import (
	"context"

	damagetypesv1 "github.com/prodzombie/quintaedizione.api/api/proto/damagetypes/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type GRPCHandler struct {
	damagetypesv1.UnimplementedDamageTypesServiceServer
	service Service
	list    func(context.Context) ([]platformmongo.Summary, error)
}

func NewGRPCHandler(service Service, list func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListDamageTypes(ctx context.Context, _ *damagetypesv1.ListDamageTypesRequest) (*damagetypesv1.ListDamageTypesResponse, error) {
	summaries, err := h.list(ctx)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "damagetypes", "")
	}
	response := &damagetypesv1.ListDamageTypesResponse{}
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
