package app

import (
	"context"
	"log/slog"

	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"github.com/prodzombie/quintaedizione.api/internal/config"
)

type Dependencies struct {
	ClassesService *classes.Service
	Ping           func(context.Context) error
	Logger         *slog.Logger
	Config         *config.Config
}
