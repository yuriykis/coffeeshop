// Package grpc holds the counter's adapters that talk to other services over
// gRPC.
package grpc

import (
	"context"
	"fmt"

	googlegrpc "google.golang.org/grpc"

	"github.com/yuriykis/coffeeshop/internal/counter/entity"
	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
	productv1 "github.com/yuriykis/coffeeshop/proto/product/v1"
)

// ProductCatalog reads current product data from ProductService.
type ProductCatalog struct {
	client productv1.ProductServiceClient
}

// NewProductCatalog creates a ProductCatalog that asks ProductService for
// products over conn.
func NewProductCatalog(conn googlegrpc.ClientConnInterface) *ProductCatalog {
	return &ProductCatalog{client: productv1.NewProductServiceClient(conn)}
}

// Catalog returns the current name and price of each of itemTypes. Item
// types ProductService does not know are left out.
func (p *ProductCatalog) Catalog(
	ctx context.Context,
	itemTypes []commonv1.ItemType,
) (entity.Catalog, error) {
	if len(itemTypes) == 0 {
		return entity.Catalog{}, nil
	}

	resp, err := p.client.GetItemsByType(
		ctx,
		&productv1.GetItemsByTypeRequest{
			ItemTypes: itemTypes,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("get items from product service: %w", err)
	}

	catalog := make(entity.Catalog, len(resp.GetItems()))
	for _, item := range resp.GetItems() {
		catalog[item.GetType()] = entity.Product{
			Name:  item.GetName(),
			Price: item.GetPrice(),
		}
	}

	return catalog, nil
}
