package app

import (
	"context"

	"github.com/yuriykis/coffeeshop/internal/barista/config"
	"github.com/yuriykis/coffeeshop/pkg/logger"
)

type App struct {
	l   *logger.Logger
	cfg *config.Config
}

func New(l *logger.Logger, cfg *config.Config) *App {
	return &App{l: l, cfg: cfg}
}

// Run keeps the worker alive until ctx is canceled.
func (a *App) Run(ctx context.Context) {
	a.l.Info("Init %s %s", a.cfg.Name, a.cfg.Version)

	// Consumer
	// ...

	a.l.Info("barista worker ready")

	<-ctx.Done()
	a.l.Info("shutting down")
}
