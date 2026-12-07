package inbound

import (
	"context"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"

	languagesv1 "github.com/prodzombie/quintaedizione.api/api/proto/languages/v1"
	"github.com/prodzombie/quintaedizione.api/internal/languages"
)

type detailReader interface {
	GetLanguage(context.Context, string) (*languages.Language, error)
}

type GRPCHandler struct {
	languagesv1.UnimplementedLanguagesServiceServer
	service detailReader
	list    func(context.Context) ([]platformmongo.Summary, error)
}

func NewGRPCHandler(service detailReader, list func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListLanguages(ctx context.Context, _ *languagesv1.ListLanguagesRequest) (*languagesv1.ListLanguagesResponse, error) {
	summaries, err := h.list(ctx)
	if err != nil {
		return nil, err
	}
	response := &languagesv1.ListLanguagesResponse{}
	for _, summary := range summaries {
		response.Items = append(response.Items, &languagesv1.LanguageSummary{Slug: summary.Slug, Name: summary.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetLanguage(ctx context.Context, request *languagesv1.GetLanguageRequest) (*languagesv1.GetLanguageResponse, error) {
	record, err := h.service.GetLanguage(ctx, request.GetSlug())
	if err != nil {
		return nil, err
	}

	return &languagesv1.GetLanguageResponse{Language: &languagesv1.Language{Slug: record.Slug, Name: record.Name, IsRare: record.IsRare}}, nil
}
