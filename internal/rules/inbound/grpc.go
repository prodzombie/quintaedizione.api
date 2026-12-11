package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/rules/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
)

type GRPCHandler struct {
	pb.UnimplementedRulesServiceServer
	service Service
	list    platformgrpc.PageReader
}

func NewGRPCHandler(service Service, list platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListRules(ctx context.Context, req *pb.ListRulesRequest) (*pb.ListRulesResponse, error) {
	items, next, err := h.list(ctx, req.GetPageSize(), req.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "rules", "")
	}
	response := &pb.ListRulesResponse{NextPageToken: next}
	for _, item := range items {
		response.Items = append(response.Items, &pb.RuleSummary{Slug: item.Slug, Name: item.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetRule(ctx context.Context, req *pb.GetRuleRequest) (*pb.GetRuleResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetRule(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "rule", req.GetSlug())
	}
	detail := &pb.Rule{}
	if err := platformgrpc.DecodeDetail(record, detail); err != nil {
		return nil, platformgrpc.ReadError(err, "rule", req.GetSlug())
	}
	return &pb.GetRuleResponse{Rule: detail}, nil
}
