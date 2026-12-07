package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/rules/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type GRPCHandler struct {
	pb.UnimplementedRulesServiceServer
	service Service
	list    func(context.Context) ([]platformmongo.Summary, error)
}

func NewGRPCHandler(service Service, list func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListRules(ctx context.Context, req *pb.ListRulesRequest) (*pb.ListRulesResponse, error) {
	items, err := h.list(ctx)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "rules", "")
	}
	response := &pb.ListRulesResponse{}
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
	var parent string
	if record.Parent != nil {
		parent = record.Parent.Slug
	}
	return &pb.GetRuleResponse{Rule: &pb.Rule{Slug: record.Slug, Name: record.Name, ParentSlug: parent}}, nil
}
