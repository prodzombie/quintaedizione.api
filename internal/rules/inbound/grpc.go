package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/rules/v1"
)

type GRPCHandler struct {
	pb.UnimplementedRulesServiceServer
	service Service
}

func (h *GRPCHandler) GetRule(ctx context.Context, req *pb.GetRuleRequest) (*pb.GetRuleResponse, error) {
	record, err := h.service.GetRule(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}
	var parent string
	if record.Parent != nil {
		parent = record.Parent.Slug
	}
	return &pb.GetRuleResponse{Rule: &pb.Rule{Slug: record.Slug, Name: record.Name, ParentSlug: parent}}, nil
}
