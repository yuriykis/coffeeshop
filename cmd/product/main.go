package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/yuriykis/coffeeshop/cmd/product/config"
	"github.com/yuriykis/coffeeshop/pkg/logger"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	l := logger.New(cfg.Level)

	l.Info("Hello %s %s", cfg.Name, cfg.Version)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
}
