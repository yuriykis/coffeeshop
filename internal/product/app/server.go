package app

import (
	"context"
	"fmt"

	"github.com/yuriykis/coffeeshop/pkg/logger"
	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
	productv1 "github.com/yuriykis/coffeeshop/proto/product/v1"
)

type productRepository interface {
	GetAll(ctx context.Context) ([]*productv1.Item, error)
	GetByTypes(
		ctx context.Context,
		itemTypes []commonv1.ItemType,
	) ([]*productv1.Item, error)
}

type productServer struct {
	productv1.UnimplementedProductServiceServer

	l           *logger.Logger
	productRepo productRepository
}

func newProductServer(
	l *logger.Logger,
	productRepo productRepository,
) *productServer {
	return &productServer{l: l, productRepo: productRepo}
}

func (s *productServer) GetItemTypes(
	ctx context.Context, _ *productv1.GetItemTypesRequest,
) (*productv1.GetItemTypesResponse, error) {
	s.l.Info("gRPC: GetItemTypes")

	items, err := s.productRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}

	return &productv1.GetItemTypesResponse{
		Items: items,
	}, nil
}

func (s *productServer) GetItemsByType(
	ctx context.Context, req *productv1.GetItemsByTypeRequest,
) (*productv1.GetItemsByTypeResponse, error) {
	s.l.Info("gRPC: GetItemsByType")

	items, err := s.productRepo.GetByTypes(ctx, req.GetItemTypes())
	if err != nil {
		return nil, fmt.Errorf("get products by type: %w", err)
	}

	return &productv1.GetItemsByTypeResponse{
		Items: items,
	}, nil
}
