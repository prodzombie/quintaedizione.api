package inbound

import (
	"context"

	languagesv1 "github.com/prodzombie/quintaedizione.api/api/proto/languages/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
)

type GRPCHandler struct {
	languagesv1.UnimplementedLanguagesServiceServer
	service Service
	list    platformgrpc.PageReader
}

func NewGRPCHandler(service Service, list platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListLanguages(ctx context.Context, request *languagesv1.ListLanguagesRequest) (*languagesv1.ListLanguagesResponse, error) {
	summaries, next, err := h.list(ctx, request.GetPageSize(), request.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "languages", "")
	}
	response := &languagesv1.ListLanguagesResponse{NextPageToken: next}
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
