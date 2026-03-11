package handlers

import (
	"buildlab/internal/ai"
	"buildlab/internal/config"
	"buildlab/internal/database"
	"buildlab/internal/realtime"
	"buildlab/internal/templates"

	"github.com/gorilla/sessions"
)

type Dependencies struct {
	Config      config.Config
	DB          *database.DB
	Store       *sessions.CookieStore
	Renderer    templates.Renderer
	RealtimeHub *realtime.Hub
	AIClient    *ai.Client
}
