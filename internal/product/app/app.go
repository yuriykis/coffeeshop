package app

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"

	"github.com/yuriykis/coffeeshop/internal/product/config"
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
	productv1.RegisterProductServiceServer(srv, &productServer{l: a.l})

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

type productServer struct {
	productv1.UnimplementedProductServiceServer

	l *logger.Logger
}

func (s *productServer) GetItemTypes(
	_ context.Context, _ *productv1.GetItemTypesRequest,
) (*productv1.GetItemTypesResponse, error) {
	s.l.Info("gRPC: GetItemTypes")

	return &productv1.GetItemTypesResponse{
		ItemTypes: []*productv1.ItemType{
			{Name: "CAPPUCCINO", Type: 0},
			{Name: "COFFEE_BLACK", Type: 1},
			{Name: "COFFEE_WITH_ROOM", Type: 2},
			{Name: "ESPRESSO", Type: 3},
			{Name: "ESPRESSO_DOUBLE", Type: 4},
			{Name: "LATTE", Type: 5},
			{Name: "CAKEPOP", Type: 6},
			{Name: "CROISSANT", Type: 7},
			{Name: "MUFFIN", Type: 8},
			{Name: "CROISSANT_CHOCOLATE", Type: 9},
		},
	}, nil
}
