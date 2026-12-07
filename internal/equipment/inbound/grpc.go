package inbound

import (
	"context"

	equipmentv1 "github.com/prodzombie/quintaedizione.api/api/proto/equipment/v1"
	"github.com/prodzombie/quintaedizione.api/internal/equipment"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type detailReader interface {
	GetDetail(context.Context, string) (*equipment.Equipment, error)
}

type GRPCHandler struct {
	equipmentv1.UnimplementedEquipmentServiceServer
	service detailReader
}

func NewGRPCHandler(service detailReader) *GRPCHandler {
	return &GRPCHandler{service: service}
}

func (h *GRPCHandler) GetEquipment(ctx context.Context, request *equipmentv1.GetEquipmentRequest) (*equipmentv1.GetEquipmentResponse, error) {
	record, err := h.service.GetDetail(ctx, request.GetSlug())
	if err != nil {
		return nil, err
	}
	data := *record
	slug, _ := data["slug"].(string)
	name, _ := data["name"].(string)
	cost, _ := data["cost"].(bson.M)
	unit, _ := cost["unit"].(string)
	return &equipmentv1.GetEquipmentResponse{Equipment: &equipmentv1.Equipment{Slug: slug, Name: name, CostUnit: unit}}, nil
}
