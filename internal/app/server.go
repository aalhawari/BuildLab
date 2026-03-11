package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"buildlab/internal/ai"
	"buildlab/internal/config"
	"buildlab/internal/database"
	"buildlab/internal/handlers"
	"buildlab/internal/realtime"
	"buildlab/internal/routes"
	"buildlab/internal/templates"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
)

type Server struct {
	cfg        config.Config
	db         *database.DB
	router     *gin.Engine
	httpServer *http.Server
}

func NewServer() (*Server, error) {
	cfg := config.Load()

	db, err := database.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	if err := db.EnsureSchema(context.Background()); err != nil {
		return nil, err
	}

	if err := db.EnsureAdmin(context.Background(), cfg.AdminEmail, cfg.AdminPassword); err != nil {
		return nil, err
	}

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}

	store := sessions.NewCookieStore([]byte(cfg.SessionSecret))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   int((24 * time.Hour).Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   cfg.CookieSecure,
	}

	deps := handlers.Dependencies{
		Config:      cfg,
		DB:          db,
		Store:       store,
		Renderer:    templates.NewRenderer("templates"),
		RealtimeHub: realtime.NewHub(),
		AIClient:    ai.NewClient(cfg.OpenAIAPIKey, cfg.OpenAIModel),
	}

	router := gin.Default()
	router.MaxMultipartMemory = cfg.MaxUploadSize
	router.Static("/static", "./static")
	router.Static("/uploads", cfg.UploadDir)
	routes.Register(router, deps)

	return &Server{
		cfg:    cfg,
		db:     db,
		router: router,
		httpServer: &http.Server{
			Addr:              cfg.ServerAddress,
			Handler:           router,
			ReadHeaderTimeout: 5 * time.Second,
		},
	}, nil
}

func (s *Server) Run() error {
	return s.httpServer.ListenAndServe()
}
