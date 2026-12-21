// Package usecase is the counter's application layer. A use case loads domain
// objects through a repository, lets them make the business decision and has
// the repository store the result. It knows nothing about gRPC, RabbitMQ or
// SQL.
package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/yuriykis/coffeeshop/internal/counter/entity"
	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
)

// OrderRepository loads an order, lets fn change it and stores the change
// atomically.
type OrderRepository interface {
	Update(
		ctx context.Context,
		orderID uuid.UUID,
		fn func(*entity.Order) error,
	) error
}

type ProductCatalog interface {
	Catalog(ctx context.Context, itemTypes []commonv1.ItemType) (entity.Catalog, error)
}

// OrderService runs the use cases that change existing orders.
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

func (s *OrderService) PlaceOrder(
	orderSource commonv1.OrderSource,
	loyaltyMemberID uuid.UUID,
	items []entity.OrderedItem,
	catalog entity.Catalog, // TODO: remove
) (*entity.Order, error) {
	return entity.PlaceOrder(orderSource, loyaltyMemberID, items, catalog)
}
