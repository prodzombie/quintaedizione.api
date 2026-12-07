package mongo

import (
	"context"
	"testing"
)

func TestConnectRejectsUnverifiedConnection(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client, err := Connect(ctx, "mongodb://127.0.0.1:27017")
	if err == nil || client != nil {
		t.Fatalf("Connect returned client %v and error %v after startup was canceled", client, err)
	}
}
