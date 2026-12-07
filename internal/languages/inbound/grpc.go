package inbound

import (
	"context"

	languagesv1 "github.com/prodzombie/quintaedizione.api/api/proto/languages/v1"
	"github.com/prodzombie/quintaedizione.api/internal/languages"
)

type detailReader interface {
	GetLanguage(context.Context, string) (*languages.Language, error)
}

type GRPCHandler struct {
	languagesv1.UnimplementedLanguagesServiceServer
	service detailReader
}

func NewGRPCHandler(service detailReader) *GRPCHandler {
	return &GRPCHandler{service: service}
}

func (h *GRPCHandler) GetLanguage(ctx context.Context, request *languagesv1.GetLanguageRequest) (*languagesv1.GetLanguageResponse, error) {
	record, err := h.service.GetLanguage(ctx, request.GetSlug())
	if err != nil {
		return nil, err
	}

	return &languagesv1.GetLanguageResponse{Language: &languagesv1.Language{Slug: record.Slug, Name: record.Name, IsRare: record.IsRare}}, nil
}
