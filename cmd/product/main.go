package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/yuriykis/coffeeshop/internal/product/app"
	"github.com/yuriykis/coffeeshop/internal/product/config"
	"github.com/yuriykis/coffeeshop/pkg/logger"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	l := logger.New(cfg.Level)

	// ctx is canceled on Ctrl+C or SIGTERM, which stops the app gracefully.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	err = app.New(l, cfg).Run(ctx)

	stop()

	if err != nil {
		l.Fatal("app: %s", err)
	}
}
