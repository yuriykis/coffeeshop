// Package eventhandlers holds the kitchen's business logic for incoming
// events. It knows nothing about RabbitMQ or Postgres: those come in through
// the interfaces below.
package eventhandlers

import (
	"context"
	"fmt"
	"time"

	"github.com/yuriykis/coffeeshop/internal/event"
	"github.com/yuriykis/coffeeshop/internal/kitchen/entity"
	"github.com/yuriykis/coffeeshop/pkg/logger"
)

const prepDuration = 2 * time.Second

// OrderRepository stores kitchen orders.
type OrderRepository interface {
	Create(ctx context.Context, order *entity.KitchenOrder) error
}

// OrderUpPublisher tells the counter that an item is ready.
type OrderUpPublisher interface {
	PublishOrderUp(ctx context.Context, ev event.OrderUp) error
}

// KitchenOrderedHandler prepares a dish, saves it and reports it as ready.
type KitchenOrderedHandler struct {
	l    *logger.Logger
	repo OrderRepository
	pub  OrderUpPublisher
}

// NewKitchenOrderedHandler creates a KitchenOrderedHandler.
func NewKitchenOrderedHandler(
	l *logger.Logger,
	repo OrderRepository,
	pub OrderUpPublisher,
) *KitchenOrderedHandler {
	return &KitchenOrderedHandler{l: l, repo: repo, pub: pub}
}

// Handle processes one KitchenOrdered event.
func (h *KitchenOrderedHandler) Handle(
	ctx context.Context,
	ev event.KitchenOrdered,
) error {
	h.l.Info(
		"kitchen order: order_id=%s line_item_id=%s name=%s price=%.2f",
		ev.OrderID, ev.LineItemID, ev.Name, ev.Price,
	)

	err := prepareFood(ctx)
	if err != nil {
		return err
	}

	order := entity.NewKitchenOrder(
		ev.OrderID,
		ev.ItemType,
		ev.Name,
		time.Now(),
	)

	err = h.repo.Create(ctx, order)
	if err != nil {
		return fmt.Errorf("save kitchen order: %w", err)
	}

	err = h.pub.PublishOrderUp(ctx, event.OrderUp{
		OrderID:    ev.OrderID,
		LineItemID: ev.LineItemID,
		ItemType:   ev.ItemType,
		Name:       ev.Name,
	})
	if err != nil {
		return fmt.Errorf("publish order up: %w", err)
	}

	return nil
}

func prepareFood(ctx context.Context) error {
	timer := time.NewTimer(prepDuration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
