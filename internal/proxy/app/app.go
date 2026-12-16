package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/yuriykis/coffeeshop/internal/proxy/config"
	"github.com/yuriykis/coffeeshop/pkg/logger"
	counterv1 "github.com/yuriykis/coffeeshop/proto/counter/v1"
	productv1 "github.com/yuriykis/coffeeshop/proto/product/v1"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 5 * time.Second
)

type App struct {
	l   *logger.Logger
	cfg *config.Config
}

func New(l *logger.Logger, cfg *config.Config) *App {
	return &App{l: l, cfg: cfg}
}

// Run serves the grpc-gateway HTTP reverse proxy until ctx is canceled.
func (a *App) Run(ctx context.Context) error {
	a.l.Info("Init %s %s", a.cfg.Name, a.cfg.Version)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	mux, err := a.newGatewayMux(runCtx)
	if err != nil {
		return err
	}

	addr := net.JoinHostPort(a.cfg.Host, a.cfg.Port)

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	stop := context.AfterFunc(runCtx, func() {
		a.l.Info("shutting down")

		shutdownCtx, shutdownCancel := context.WithTimeout(
			context.Background(),
			shutdownTimeout,
		)
		defer shutdownCancel()

		if shutdownErr := srv.Shutdown(shutdownCtx); shutdownErr != nil {
			a.l.Error("shutdown http server: %s", shutdownErr)
		}
	})
	defer stop()

	a.l.Info("http gateway start at %s", addr)

	err = srv.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}

	return nil
}

func (a *App) newGatewayMux(ctx context.Context) (*runtime.ServeMux, error) {
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	err := productv1.RegisterProductServiceHandlerFromEndpoint(
		ctx,
		mux,
		a.cfg.ProductClient.URL,
		opts,
	)
	if err != nil {
		return nil, fmt.Errorf("register product gateway handler: %w", err)
	}

	err = counterv1.RegisterCounterServiceHandlerFromEndpoint(
		ctx,
		mux,
		a.cfg.CounterClient.URL,
		opts,
	)
	if err != nil {
		return nil, fmt.Errorf("register counter gateway handler: %w", err)
	}

	return mux, nil
}
