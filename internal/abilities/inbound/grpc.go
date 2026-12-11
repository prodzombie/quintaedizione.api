package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	"github.com/prodzombie/quintaedizione.api/internal/abilities"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
)

type GRPCHandler struct {
	listSkills        platformgrpc.PageReader
	listAbilityScores platformgrpc.PageReader
	pb.UnimplementedAbilitiesServiceServer
	service *abilities.Service
}

func (h *GRPCHandler) GetAbilityScore(ctx context.Context, req *pb.GetAbilityScoreRequest) (*pb.GetAbilityScoreResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetAbilityScore(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "ability score", req.GetSlug())
	}
	detail := &pb.AbilityScore{}
	if err := platformgrpc.DecodeDetail(record, detail); err != nil {
		return nil, platformgrpc.ReadError(err, "ability score", req.GetSlug())
	}

	return &pb.GetAbilityScoreResponse{AbilityScore: detail}, nil
}

func (h *GRPCHandler) GetSkill(ctx context.Context, req *pb.GetSkillRequest) (*pb.GetSkillResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetSkill(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "skill", req.GetSlug())
	}
	detail := &pb.Skill{Slug: record.Slug, Name: record.Name}
	if ref := record.AbilityScore; ref != nil {
		detail.AbilityScore = &pb.AbilityReference{Slug: ref.Slug, Name: ref.Name}
	}
	return &pb.GetSkillResponse{Skill: detail}, nil
}

func (h *GRPCHandler) ListAbilityScores(ctx context.Context, req *pb.ListAbilityScoresRequest) (*pb.ListAbilityScoresResponse, error) {

	records, next, err := h.listAbilityScores(ctx, req.GetPageSize(), req.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "ability scores", "")
	}
	response := &pb.ListAbilityScoresResponse{NextPageToken: next}
	for _, record := range records {
		response.Items = append(response.Items, &pb.Summary{Slug: record.Slug, Name: record.Name})
	}
	return response, nil
}

func NewGRPCHandler(service *abilities.Service, listAbilityScores, listSkills platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, listAbilityScores: listAbilityScores, listSkills: listSkills}
}

func (h *GRPCHandler) ListSkills(ctx context.Context, req *pb.ListSkillsRequest) (*pb.ListSkillsResponse, error) {

	records, next, err := h.listSkills(ctx, req.GetPageSize(), req.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "skills", "")
	}
	response := &pb.ListSkillsResponse{NextPageToken: next}
	for _, record := range records {
		response.Items = append(response.Items, &pb.Summary{Slug: record.Slug, Name: record.Name})
	}
	return response, nil
}
