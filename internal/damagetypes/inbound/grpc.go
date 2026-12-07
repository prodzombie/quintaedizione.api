package inbound

import (
	"context"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"

	damagetypesv1 "github.com/prodzombie/quintaedizione.api/api/proto/damagetypes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/damagetypes"
)

type detailReader interface {
	GetDamageType(context.Context, string) (*damagetypes.DamageType, error)
}

type GRPCHandler struct {
	damagetypesv1.UnimplementedDamageTypesServiceServer
	service detailReader
	list    func(context.Context) ([]platformmongo.Summary, error)
}

func NewGRPCHandler(service detailReader, list func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListDamageTypes(ctx context.Context, _ *damagetypesv1.ListDamageTypesRequest) (*damagetypesv1.ListDamageTypesResponse, error) {
	summaries, err := h.list(ctx)
	if err != nil {
		return nil, err
	}
	response := &damagetypesv1.ListDamageTypesResponse{}
	for _, summary := range summaries {
		response.Items = append(response.Items, &damagetypesv1.DamageTypeSummary{Slug: summary.Slug, Name: summary.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetDamageType(ctx context.Context, request *damagetypesv1.GetDamageTypeRequest) (*damagetypesv1.GetDamageTypeResponse, error) {
	record, err := h.service.GetDamageType(ctx, request.GetSlug())
	if err != nil {
		return nil, err
	}

	return &damagetypesv1.GetDamageTypeResponse{DamageType: &damagetypesv1.DamageType{Slug: record.Slug, Name: record.Name, Description: record.Text}}, nil
}
