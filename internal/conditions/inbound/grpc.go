package inbound

import (
	"context"

	conditionsv1 "github.com/prodzombie/quintaedizione.api/api/proto/conditions/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type GRPCHandler struct {
	conditionsv1.UnimplementedConditionsServiceServer
	service Service
	list    func(context.Context) ([]platformmongo.Summary, error)
}

func NewGRPCHandler(service Service, list func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListConditions(ctx context.Context, _ *conditionsv1.ListConditionsRequest) (*conditionsv1.ListConditionsResponse, error) {
	summaries, err := h.list(ctx)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "conditions", "")
	}
	response := &conditionsv1.ListConditionsResponse{}
	for _, summary := range summaries {
		response.Items = append(response.Items, &conditionsv1.ConditionSummary{Slug: summary.Slug, Name: summary.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetCondition(ctx context.Context, request *conditionsv1.GetConditionRequest) (*conditionsv1.GetConditionResponse, error) {
	if err := platformgrpc.ValidateSlug(request.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetCondition(ctx, request.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "condition", request.GetSlug())
	}

	return &conditionsv1.GetConditionResponse{
		Condition: &conditionsv1.Condition{
			Slug: record.Slug, Name: record.Name,
			Description: record.Text, DescriptionParagraphs: record.Paragraphs,
		},
	}, nil
}
