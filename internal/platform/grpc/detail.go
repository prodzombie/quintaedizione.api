package grpc

import (
	"encoding/json"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// DecodeDetail applies the typed RPC contract to the HTTP detail representation.
func DecodeDetail(detail any, target proto.Message) error {
	data, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	return protojson.Unmarshal(data, target)
}
