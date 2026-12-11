package inbound

import (
	"context"
	"encoding/json"

	equipmentv1 "github.com/prodzombie/quintaedizione.api/api/proto/equipment/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	"google.golang.org/protobuf/encoding/protojson"
)

type GRPCHandler struct {
	equipmentv1.UnimplementedEquipmentServiceServer
	service DetailService
	list    platformgrpc.PageReader
}

func NewGRPCHandler(service DetailService, list platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListEquipment(ctx context.Context, request *equipmentv1.ListEquipmentRequest) (*equipmentv1.ListEquipmentResponse, error) {
	summaries, next, err := h.list(ctx, request.GetPageSize(), request.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "equipment", "")
	}
	response := &equipmentv1.ListEquipmentResponse{NextPageToken: next}
	for _, summary := range summaries {
		response.Items = append(response.Items, &equipmentv1.EquipmentSummary{Slug: summary.Slug, Name: summary.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetEquipment(ctx context.Context, request *equipmentv1.GetEquipmentRequest) (*equipmentv1.GetEquipmentResponse, error) {
	if err := platformgrpc.ValidateSlug(request.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetDetail(ctx, request.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "equipment", request.GetSlug())
	}
	data, err := json.Marshal(record.Detail())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "equipment", request.GetSlug())
	}
	item := &equipmentv1.Equipment{}
	if err := protojson.Unmarshal(data, item); err != nil {
		return nil, platformgrpc.ReadError(err, "equipment", request.GetSlug())
	}
	return &equipmentv1.GetEquipmentResponse{Equipment: item}, nil
}
