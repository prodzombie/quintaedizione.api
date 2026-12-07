package inbound

import (
	"context"

	equipmentv1 "github.com/prodzombie/quintaedizione.api/api/proto/equipment/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type GRPCHandler struct {
	equipmentv1.UnimplementedEquipmentServiceServer
	service DetailService
	list    func(context.Context) ([]platformmongo.Summary, error)
}

func NewGRPCHandler(service DetailService, list func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListEquipment(ctx context.Context, _ *equipmentv1.ListEquipmentRequest) (*equipmentv1.ListEquipmentResponse, error) {
	summaries, err := h.list(ctx)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "equipment", "")
	}
	response := &equipmentv1.ListEquipmentResponse{}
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
	data := *record
	slug, _ := data["slug"].(string)
	name, _ := data["name"].(string)
	item := &equipmentv1.Equipment{Slug: slug, Name: name}
	if cost := data["cost"]; cost != nil {
		raw, err := bson.Marshal(cost)
		if err != nil {
			return nil, platformgrpc.ReadError(err, "equipment", request.GetSlug())
		}
		item.Cost = &equipmentv1.Cost{}
		if err := bson.Unmarshal(raw, item.Cost); err != nil {
			return nil, platformgrpc.ReadError(err, "equipment", request.GetSlug())
		}
	}
	return &equipmentv1.GetEquipmentResponse{Equipment: item}, nil
}
