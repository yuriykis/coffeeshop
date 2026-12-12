package app

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"

	"github.com/yuriykis/coffeeshop/internal/product/config"
	"github.com/yuriykis/coffeeshop/pkg/logger"
	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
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
	productv1.RegisterProductServiceServer(srv, newProductServer(a.l))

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

	l      *logger.Logger
	items  []*productv1.Item
	byType map[commonv1.ItemType]*productv1.Item
}

func newProductServer(l *logger.Logger) *productServer {
	items := []*productv1.Item{
		{
			Type:  commonv1.ItemType_ITEM_TYPE_CAPPUCCINO,
			Name:  "CAPPUCCINO",
			Price: 4.5,
		},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_COFFEE_BLACK,
			Name:  "COFFEE_BLACK",
			Price: 3,
		},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_COFFEE_WITH_ROOM,
			Name:  "COFFEE_WITH_ROOM",
			Price: 3,
		},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_ESPRESSO,
			Name:  "ESPRESSO",
			Price: 3.5,
		},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_ESPRESSO_DOUBLE,
			Name:  "ESPRESSO_DOUBLE",
			Price: 4.5,
		},
		{Type: commonv1.ItemType_ITEM_TYPE_LATTE, Name: "LATTE", Price: 4.5},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_CAKEPOP,
			Name:  "CAKEPOP",
			Price: 2.5,
		},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_CROISSANT,
			Name:  "CROISSANT",
			Price: 3.25,
		},
		{Type: commonv1.ItemType_ITEM_TYPE_MUFFIN, Name: "MUFFIN", Price: 3},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_CROISSANT_CHOCOLATE,
			Name:  "CROISSANT_CHOCOLATE",
			Price: 3.5,
		},
	}

	byType := make(map[commonv1.ItemType]*productv1.Item, len(items))
	for _, item := range items {
		byType[item.GetType()] = item
	}

	return &productServer{
		l:      l,
		items:  items,
		byType: byType,
	}
}

func (s *productServer) GetItemTypes(
	_ context.Context, _ *productv1.GetItemTypesRequest,
) (*productv1.GetItemTypesResponse, error) {
	s.l.Info("gRPC: GetItemTypes")

	return &productv1.GetItemTypesResponse{
		Items: s.items,
	}, nil
}

func (s *productServer) GetItemsByType(
	_ context.Context, req *productv1.GetItemsByTypeRequest,
) (*productv1.GetItemsByTypeResponse, error) {
	s.l.Info("gRPC: GetItemsByType")

	items := make([]*productv1.Item, 0, len(req.GetItemTypes()))
	for _, itemType := range req.GetItemTypes() {
		item, ok := s.byType[itemType]
		if !ok {
			continue
		}

		items = append(items, item)
	}

	return &productv1.GetItemsByTypeResponse{
		Items: items,
	}, nil
}
