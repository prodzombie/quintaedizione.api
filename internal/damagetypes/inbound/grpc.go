package inbound

import (
	"context"

	damagetypesv1 "github.com/prodzombie/quintaedizione.api/api/proto/damagetypes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/damagetypes"
)

type detailReader interface {
	GetDamageType(context.Context, string) (*damagetypes.DamageType, error)
}

type GRPCHandler struct {
	damagetypesv1.UnimplementedDamageTypesServiceServer
	service detailReader
}

func NewGRPCHandler(service detailReader) *GRPCHandler {
	return &GRPCHandler{service: service}
}

func (h *GRPCHandler) GetDamageType(ctx context.Context, request *damagetypesv1.GetDamageTypeRequest) (*damagetypesv1.GetDamageTypeResponse, error) {
	record, err := h.service.GetDamageType(ctx, request.GetSlug())
	if err != nil {
		return nil, err
	}

	return &damagetypesv1.GetDamageTypeResponse{DamageType: &damagetypesv1.DamageType{Slug: record.Slug, Name: record.Name, Description: record.Text}}, nil
}
