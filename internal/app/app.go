package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"go.mongodb.org/mongo-driver/v2/mongo"

	openapiv1 "github.com/prodzombie/quintaedizione.api/api/openapi/v1"
	openapiv2 "github.com/prodzombie/quintaedizione.api/api/openapi/v2"
	"github.com/prodzombie/quintaedizione.api/internal/catalogv2"
	"github.com/prodzombie/quintaedizione.api/internal/classes/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/config"
	"github.com/prodzombie/quintaedizione.api/internal/health"
	custommw "github.com/prodzombie/quintaedizione.api/internal/middleware"
	platformhttp "github.com/prodzombie/quintaedizione.api/internal/platform/http"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	searchin "github.com/prodzombie/quintaedizione.api/internal/search/inbound"
)

type App struct {
	client    *mongo.Client
	deps      *Dependencies
	router    chi.Router
	catalogV2 *catalogv2.Service
}

func New(cfg *config.Config, logger *slog.Logger) (*App, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := platformmongo.Connect(ctx, cfg.Database.URI)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	return newApp(client, cfg, logger), nil
}

func newApp(client *mongo.Client, cfg *config.Config, logger *slog.Logger) *App {
	if cfg.APIKey == "" {
		logger.Warn("API_KEY is not set — authentication is disabled (dev mode)")
	}

	deps := newDependencies(client, cfg, logger)

	app := &App{deps: deps, client: client}
	app.catalogV2 = catalogv2.New(cfg.Database.Edition, catalogv2.MongoLoader(client.Database(cfg.Database.Name), cfg.Database.Edition), app.catalogV2Detail)
	app.setupRoutes()

	return app
}

func (a *App) setupRoutes() {
	r := chi.NewRouter()

	// Base middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(custommw.Logger(a.deps.Logger))
	r.Use(middleware.Compress(5))

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   a.deps.Config.CORS.AllowedOrigins,
		AllowedMethods:   a.deps.Config.CORS.AllowedMethods,
		AllowedHeaders:   []string{"Accept", "Accept-Language", "Authorization", "Content-Type", "X-API-Key"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           a.deps.Config.CORS.MaxAge,
	}))

	// Rate limiting
	if a.deps.Config.RateLimit.Enabled {
		r.Use(httprate.LimitByIP(a.deps.Config.RateLimit.RequestsPerMinute, time.Minute))
	}

	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// Public endpoints
	healthHandler := health.NewHandler(a.deps.Ping, a.deps.Config.Version)
	r.Get("/health", healthHandler.ServeHTTP)
	r.Get("/health/live", healthHandler.Liveness)
	r.Get("/swagger", openapiv1.ServeOpenAPI)
	r.Get("/swagger/v2", openapiv2.ServeOpenAPI)

	// Protected API routes
	r.Route("/v1", func(r chi.Router) {
		r.Use(custommw.APIKey(a.deps.Config.APIKey))

		classesHandler := inbound.NewHandler(a.deps.ClassesService)
		r.Mount("/classes", classesHandler.Routes())
		cfg := a.deps.Config.Database
		a.mountCatalogRoutes(r, a.client.Database(cfg.Name), cfg.Edition)
		r.With(platformhttp.CatalogLanguage).Mount("/search", searchin.NewHTTPHandler(a.deps.SearchService).Routes())
	})

	r.Route("/v2", func(r chi.Router) {
		r.Use(custommw.APIKey(a.deps.Config.APIKey))
		r.Use(platformhttp.CatalogLanguage)
		a.catalogV2.MountHTTP(r)
	})
	a.router = r
}

func (a *App) Router() http.Handler {
	return a.router
}

func (a *App) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return a.client.Disconnect(ctx)
}
