package app

import (
	"context"
	"errors"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"

	"github.com/yuriykis/coffeeshop/internal/product/config"
	"github.com/yuriykis/coffeeshop/pkg/logger"
	productv1 "github.com/yuriykis/coffeeshop/proto/product/v1"
)

func Run(cfg *config.Config) {
	l := logger.New(cfg.Level)
	l.Info("Init %s %s", cfg.Name, cfg.Version)

	// Repository
	// ...

	// Use case
	// ...

	// gRPC Server
	addr := net.JoinHostPort(cfg.Host, cfg.Port)

	lis, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", addr)
	if err != nil {
		l.Fatal("listen on %s: %s", addr, err)
	}

	srv := grpc.NewServer()
	productv1.RegisterProductServiceServer(srv, &productServer{l: l})

	go func() {
		l.Info("grpc server start at %s", lis.Addr())

		err := srv.Serve(lis)
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			l.Fatal("grpc server: %s", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	l.Info("shutting down")

	srv.GracefulStop()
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
