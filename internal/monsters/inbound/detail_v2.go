package inbound

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v2"
	"github.com/prodzombie/quintaedizione.api/internal/monsters"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/protobuf/encoding/protojson"
)

func versionedDetail(record *monsters.Monster) ([]byte, error) {
	data, err := json.Marshal(record)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	hp := map[string]json.RawMessage{"value": fields["hit_points"], "dice": fields["hit_dice"]}
	if roll, ok := fields["hit_points_roll"]; ok {
		hp["roll"] = roll
	}
	fields["hit_points"], err = json.Marshal(hp)
	if err != nil {
		return nil, err
	}
	delete(fields, "hit_dice")
	delete(fields, "hit_points_roll")
	return json.Marshal(fields)
}

func (h *Handler) VersionedRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/{monster_slug}", func(w http.ResponseWriter, r *http.Request) {
		slug := chi.URLParam(r, "monster_slug")
		if err := shared.ValidateID("monster_slug", slug); err != nil {
			shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
			return
		}
		record, err := h.service.GetDetail(r.Context(), slug)
		if err != nil {
			shared.WriteError(w, err)
			return
		}
		data, err := versionedDetail(record)
		if err != nil {
			shared.WriteError(w, err)
			return
		}
		shared.WriteJSON(w, http.StatusOK, json.RawMessage(data))
	})
	return r
}

type VersionedGRPCHandler struct {
	pb.UnimplementedMonstersServiceServer
	service DetailService
}

func NewVersionedGRPCHandler(service DetailService) *VersionedGRPCHandler {
	return &VersionedGRPCHandler{service: service}
}

func (h *VersionedGRPCHandler) GetMonster(ctx context.Context, req *pb.GetMonsterRequest) (*pb.GetMonsterResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetDetail(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "monster", req.GetSlug())
	}
	data, err := versionedDetail(record)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "monster", req.GetSlug())
	}
	monster := &pb.Monster{}
	if err := protojson.Unmarshal(data, monster); err != nil {
		return nil, platformgrpc.ReadError(err, "monster", req.GetSlug())
	}
	monster.SwimSpeed = record.Speed.Swim
	return &pb.GetMonsterResponse{Monster: monster}, nil
}
