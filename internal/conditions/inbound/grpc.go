package inbound

import (
	"context"

	conditionsv1 "github.com/prodzombie/quintaedizione.api/api/proto/conditions/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
)

type GRPCHandler struct {
	conditionsv1.UnimplementedConditionsServiceServer
	service Service
	list    platformgrpc.PageReader
}

func NewGRPCHandler(service Service, list platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListConditions(ctx context.Context, request *conditionsv1.ListConditionsRequest) (*conditionsv1.ListConditionsResponse, error) {
	summaries, next, err := h.list(ctx, request.GetPageSize(), request.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "conditions", "")
	}
	response := &conditionsv1.ListConditionsResponse{NextPageToken: next}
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
