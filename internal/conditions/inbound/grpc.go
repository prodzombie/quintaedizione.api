package inbound

import (
	"context"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"

	conditionsv1 "github.com/prodzombie/quintaedizione.api/api/proto/conditions/v1"
	"github.com/prodzombie/quintaedizione.api/internal/conditions"
)

type detailReader interface {
	GetCondition(context.Context, string) (*conditions.Condition, error)
}

type GRPCHandler struct {
	conditionsv1.UnimplementedConditionsServiceServer
	service detailReader
	list    func(context.Context) ([]platformmongo.Summary, error)
}

func NewGRPCHandler(service detailReader, list func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListConditions(ctx context.Context, _ *conditionsv1.ListConditionsRequest) (*conditionsv1.ListConditionsResponse, error) {
	summaries, err := h.list(ctx)
	if err != nil {
		return nil, err
	}
	response := &conditionsv1.ListConditionsResponse{}
	for _, summary := range summaries {
		response.Items = append(response.Items, &conditionsv1.ConditionSummary{Slug: summary.Slug, Name: summary.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetCondition(ctx context.Context, request *conditionsv1.GetConditionRequest) (*conditionsv1.GetConditionResponse, error) {
	record, err := h.service.GetCondition(ctx, request.GetSlug())
	if err != nil {
		return nil, err
	}

	return &conditionsv1.GetConditionResponse{Condition: &conditionsv1.Condition{Slug: record.Slug, Name: record.Name, Description: record.Text}}, nil
}
