// Package usecase is the counter's application layer. A use case loads domain
// objects through a repository, lets them make the business decision and has
// the repository store the result. It knows nothing about gRPC, RabbitMQ or
// SQL.
package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/yuriykis/coffeeshop/internal/counter/entity"
	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
)

// OrderRepository stores orders.
type OrderRepository interface {
	// Create stores a new order.
	Create(ctx context.Context, order *entity.Order) error
	// Update loads an order, lets fn change it and stores the change
	// atomically.
	Update(
		ctx context.Context,
		orderID uuid.UUID,
		fn func(*entity.Order) error,
	) error
}

type ProductCatalog interface {
	Catalog(ctx context.Context, itemTypes []commonv1.ItemType) (entity.Catalog, error)
}

// OrderService runs the use cases that place and change orders.
type OrderService struct {
	orders  OrderRepository
	catalog ProductCatalog
}

// NewOrderService creates an OrderService that stores orders in orders.
func NewOrderService(orders OrderRepository, catalog ProductCatalog) *OrderService {
	return &OrderService{
		orders:  orders,
		catalog: catalog,
	}
}

// FulfillLineItem records that a line item of an order is ready. The order
// itself decides whether it is now fulfilled as a whole.
func (s *OrderService) FulfillLineItem(
	ctx context.Context,
	orderID, lineItemID uuid.UUID,
) error {
	return s.orders.Update(ctx, orderID, func(order *entity.Order) error {
		return order.FulfillLineItem(lineItemID)
	})
}

// PlaceOrder builds a new order from the current product catalog and stores
// it.
func (s *OrderService) PlaceOrder(
	ctx context.Context,
	orderSource commonv1.OrderSource,
	loyaltyMemberID uuid.UUID,
	items []entity.OrderedItem,
) (*entity.Order, error) {
	catalog, err := s.catalog.Catalog(ctx, uniqueItemTypes(items))
	if err != nil {
		return nil, fmt.Errorf("get product catalog: %w", err)
	}

	order, err := entity.PlaceOrder(orderSource, loyaltyMemberID, items, catalog)
	if err != nil {
		return nil, err
	}

	if err := s.orders.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	return order, nil
}

func uniqueItemTypes(items []entity.OrderedItem) []commonv1.ItemType {
	seen := make(map[commonv1.ItemType]struct{}, len(items))
	types := make([]commonv1.ItemType, 0, len(items))

	for _, item := range items {
		if _, ok := seen[item.ItemType]; ok {
			continue
		}

		seen[item.ItemType] = struct{}{}
		types = append(types, item.ItemType)
	}

	return types
}
