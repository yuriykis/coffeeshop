package app

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/yuriykis/coffeeshop/internal/product/config"
	"github.com/yuriykis/coffeeshop/pkg/logger"
)

func Run(cfg *config.Config) {
	l := logger.New(cfg.Level)
	l.Info("Init %s %s", cfg.Name, cfg.Version)

	// Repository
	// ...

	// Use case
	// ...

	// HTTP Server
	// ...

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
}
