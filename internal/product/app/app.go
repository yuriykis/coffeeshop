package app

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"

	"github.com/yuriykis/coffeeshop/internal/product/config"
	"github.com/yuriykis/coffeeshop/internal/product/repo"
	"github.com/yuriykis/coffeeshop/pkg/logger"
	productv1 "github.com/yuriykis/coffeeshop/proto/product/v1"
)

type App struct {
	l   *logger.Logger
	cfg *config.Config
}

func New(l *logger.Logger, cfg *config.Config) *App {
	return &App{l: l, cfg: cfg}
}

// Run serves gRPC until ctx is canceled, then stops the server gracefully.
func (a *App) Run(ctx context.Context) error {
	a.l.Info("Init %s %s", a.cfg.Name, a.cfg.Version)

	addr := net.JoinHostPort(a.cfg.Host, a.cfg.Port)

	lis, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	srv := grpc.NewServer()
	productv1.RegisterProductServiceServer(
		srv,
		newProductServer(a.l, repo.NewProductRepo()),
	)

	go func() {
		<-ctx.Done()
		a.l.Info("shutting down")
		srv.GracefulStop()
	}()

	a.l.Info("grpc server start at %s", lis.Addr())

	err = srv.Serve(lis)
	if err != nil {
		return fmt.Errorf("grpc server: %w", err)
	}

	return nil
}
