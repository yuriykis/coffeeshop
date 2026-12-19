// Package usecase is the counter's application layer. A use case loads domain
// objects through a repository, lets them make the business decision and has
// the repository store the result. It knows nothing about gRPC, RabbitMQ or
// SQL.
package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/yuriykis/coffeeshop/internal/counter/entity"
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

// OrderService runs the use cases that change existing orders.
type OrderService struct {
	orders OrderRepository
}

// NewOrderService creates an OrderService that stores orders in orders.
func NewOrderService(orders OrderRepository) *OrderService {
	return &OrderService{orders: orders}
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
