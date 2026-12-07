package app

import (
	classesv1 "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/classes/inbound"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
)

func (a *App) NewGRPCServer() *platformgrpc.Server {
	server := platformgrpc.NewServer(a.deps.Config.APIKey)
	classesv1.RegisterClassesServiceServer(server, inbound.NewGRPCHandler(a.deps.ClassesService))
	return server
}
