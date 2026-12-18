// Package eventhandlers holds the barista's business logic for incoming
// events. It knows nothing about RabbitMQ or Postgres: those come in through
// the interfaces below.
package eventhandlers

import (
	"context"
	"fmt"
	"time"

	"github.com/yuriykis/coffeeshop/internal/barista/entity"
	"github.com/yuriykis/coffeeshop/internal/event"
	"github.com/yuriykis/coffeeshop/pkg/logger"
)

const prepDuration = 2 * time.Second

// OrderRepository stores barista orders.
type OrderRepository interface {
	Create(ctx context.Context, order *entity.BaristaOrder) error
}

// OrderUpPublisher tells the counter that an item is ready.
type OrderUpPublisher interface {
	PublishOrderUp(ctx context.Context, ev event.OrderUp) error
}

// BaristaOrderedHandler prepares a drink, saves it and reports it as ready.
type BaristaOrderedHandler struct {
	l    *logger.Logger
	repo OrderRepository
	pub  OrderUpPublisher
}

// NewBaristaOrderedHandler creates a BaristaOrderedHandler.
func NewBaristaOrderedHandler(
	l *logger.Logger,
	repo OrderRepository,
	pub OrderUpPublisher,
) *BaristaOrderedHandler {
	return &BaristaOrderedHandler{l: l, repo: repo, pub: pub}
}

// Handle processes one BaristaOrdered event.
func (h *BaristaOrderedHandler) Handle(
	ctx context.Context,
	ev event.BaristaOrdered,
) error {
	h.l.Info(
		"barista order: order_id=%s line_item_id=%s name=%s price=%.2f",
		ev.OrderID, ev.LineItemID, ev.Name, ev.Price,
	)

	err := prepareDrink(ctx)
	if err != nil {
		return err
	}

	order := entity.NewBaristaOrder(ev.ItemType, ev.Name, time.Now())

	err = h.repo.Create(ctx, order)
	if err != nil {
		return fmt.Errorf("save barista order: %w", err)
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

func prepareDrink(ctx context.Context) error {
	timer := time.NewTimer(prepDuration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
