package app

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"

	"github.com/yuriykis/coffeeshop/internal/counter/config"
	"github.com/yuriykis/coffeeshop/pkg/logger"
	counterv1 "github.com/yuriykis/coffeeshop/proto/counter/v1"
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

	// Repository
	// ...

	// Use case
	// ...

	// gRPC Server
	addr := net.JoinHostPort(a.cfg.Host, a.cfg.Port)

	lis, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	srv := grpc.NewServer()
	counterv1.RegisterCounterServiceServer(srv, &counterServer{l: a.l})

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

type counterServer struct {
	counterv1.UnimplementedCounterServiceServer

	l *logger.Logger
}

func (s *counterServer) GetListOrderFulfillment(
	_ context.Context, _ *counterv1.GetListOrderFulfillmentRequest,
) (*counterv1.GetListOrderFulfillmentResponse, error) {
	s.l.Info("gRPC: GetListOrderFulfillment")

	return &counterv1.GetListOrderFulfillmentResponse{}, nil
}

func (s *counterServer) PlaceOrder(
	_ context.Context, _ *counterv1.PlaceOrderRequest,
) (*counterv1.PlaceOrderResponse, error) {
	s.l.Info("gRPC: PlaceOrder")

	return &counterv1.PlaceOrderResponse{}, nil
}
