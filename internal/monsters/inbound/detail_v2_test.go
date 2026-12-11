package inbound

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v2"
	"github.com/prodzombie/quintaedizione.api/internal/monsters"
)

func TestVersionedMonsterHitPoints(t *testing.T) {
	for _, roll := range []string{"2d8+2", ""} {
		service := detailFunc(func(context.Context, string) (*monsters.Monster, error) {
			return &monsters.Monster{Slug: "beast", HitPoints: 11, HitDice: "2d8", HitPointsRoll: roll}, nil
		})
		w := httptest.NewRecorder()
		NewHandler(service).VersionedRoutes().ServeHTTP(w, httptest.NewRequest("GET", "/beast", nil))
		var httpDetail struct {
			Slug string
			HP   struct {
				Value int
				Dice  string
				Roll  *string
			} `json:"hit_points"`
			LegacyDice json.RawMessage `json:"hit_dice"`
			LegacyRoll json.RawMessage `json:"hit_points_roll"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &httpDetail); err != nil {
			t.Fatal(err)
		}
		resp, err := NewVersionedGRPCHandler(service).GetMonster(t.Context(), &pb.GetMonsterRequest{Slug: "beast"})
		if err != nil {
			t.Fatal(err)
		}
		hp := resp.GetMonster().GetHitPoints()
		if w.Code != 200 || httpDetail.Slug != "beast" || resp.GetMonster().GetSlug() != "beast" ||
			httpDetail.HP.Value != 11 || hp.GetValue() != 11 || httpDetail.HP.Dice != "2d8" || hp.GetDice() != "2d8" ||
			httpDetail.LegacyDice != nil || httpDetail.LegacyRoll != nil ||
			(httpDetail.HP.Roll != nil) != (roll != "") || (hp.Roll != nil) != (roll != "") ||
			(httpDetail.HP.Roll != nil && *httpDetail.HP.Roll != roll) || hp.GetRoll() != roll {
			t.Fatalf("roll %q: HTTP %s, gRPC %v", roll, w.Body, resp)
		}
	}
}
