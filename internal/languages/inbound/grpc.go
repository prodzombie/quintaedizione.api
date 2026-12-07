package inbound

import (
	"context"

	languagesv1 "github.com/prodzombie/quintaedizione.api/api/proto/languages/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type GRPCHandler struct {
	languagesv1.UnimplementedLanguagesServiceServer
	service Service
	list    func(context.Context) ([]platformmongo.Summary, error)
}

func NewGRPCHandler(service Service, list func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListLanguages(ctx context.Context, _ *languagesv1.ListLanguagesRequest) (*languagesv1.ListLanguagesResponse, error) {
	summaries, err := h.list(ctx)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "languages", "")
	}
	response := &languagesv1.ListLanguagesResponse{}
	for _, summary := range summaries {
		response.Items = append(response.Items, &languagesv1.LanguageSummary{Slug: summary.Slug, Name: summary.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetLanguage(ctx context.Context, request *languagesv1.GetLanguageRequest) (*languagesv1.GetLanguageResponse, error) {
	if err := platformgrpc.ValidateSlug(request.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetLanguage(ctx, request.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "language", request.GetSlug())
	}

	return &languagesv1.GetLanguageResponse{Language: &languagesv1.Language{Slug: record.Slug, Name: record.Name, IsRare: record.IsRare}}, nil
}
