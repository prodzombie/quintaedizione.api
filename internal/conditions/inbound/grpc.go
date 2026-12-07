package inbound

import (
	"context"

	conditionsv1 "github.com/prodzombie/quintaedizione.api/api/proto/conditions/v1"
	"github.com/prodzombie/quintaedizione.api/internal/conditions"
)

type detailReader interface {
	GetCondition(context.Context, string) (*conditions.Condition, error)
}

type GRPCHandler struct {
	conditionsv1.UnimplementedConditionsServiceServer
	service detailReader
}

func NewGRPCHandler(service detailReader) *GRPCHandler {
	return &GRPCHandler{service: service}
}

func (h *GRPCHandler) GetCondition(ctx context.Context, request *conditionsv1.GetConditionRequest) (*conditionsv1.GetConditionResponse, error) {
	record, err := h.service.GetCondition(ctx, request.GetSlug())
	if err != nil {
		return nil, err
	}

	return &conditionsv1.GetConditionResponse{Condition: &conditionsv1.Condition{Slug: record.Slug, Name: record.Name, Description: record.Text}}, nil
}
