package grpc

import (
	"context"
	"crypto/subtle"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthv1 "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Server struct {
	*grpc.Server
	health *health.Server
}

// NewServer registers the standard health service and protects application RPCs
// with x-api-key metadata when a key is configured.
func NewServer(apiKey string) *Server {
	server := grpc.NewServer(grpc.UnaryInterceptor(
		func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			if apiKey != "" && !strings.HasPrefix(info.FullMethod, "/"+healthv1.Health_ServiceDesc.ServiceName+"/") {
				keys := metadata.ValueFromIncomingContext(ctx, "x-api-key")
				if len(keys) != 1 || subtle.ConstantTimeCompare([]byte(keys[0]), []byte(apiKey)) != 1 {
					return nil, status.Error(codes.Unauthenticated, "missing or invalid API key")
				}
			}
			lang := cataloglanguage.Match(metadata.ValueFromIncomingContext(ctx, "accept-language"))
			return handler(cataloglanguage.WithLanguage(ctx, lang), req)
		},
	))
	healthServer := health.NewServer()
	healthv1.RegisterHealthServer(server, healthServer)
	return &Server{Server: server, health: healthServer}
}

func (s *Server) Shutdown(ctx context.Context) {
	s.health.Shutdown()
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.GracefulStop()
	}()
	select {
	case <-done:
	case <-ctx.Done():
		go s.Stop()
	}
}
