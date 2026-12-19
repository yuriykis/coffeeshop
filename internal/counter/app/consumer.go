package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/yuriykis/coffeeshop/internal/counter/entity"
	"github.com/yuriykis/coffeeshop/internal/event"
	"github.com/yuriykis/coffeeshop/pkg/logger"
)

type lineItemFulfiller interface {
	FulfillLineItem(ctx context.Context, orderID, lineItemID uuid.UUID) error
}

type orderUpConsumer struct {
	l         *logger.Logger
	ch        *amqp.Channel
	msgs      <-chan amqp.Delivery
	fulfiller lineItemFulfiller
}

func newOrderUpConsumer(
	ctx context.Context,
	l *logger.Logger,
	conn *amqp.Connection,
	fulfiller lineItemFulfiller,
) (*orderUpConsumer, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("open rabbitmq consumer channel: %w", err)
	}

	msgs, err := ch.ConsumeWithContext(
		ctx,
		counterQueue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		if closeErr := ch.Close(); closeErr != nil {
			l.Error("close rabbitmq consumer channel: %s", closeErr)
		}

		return nil, fmt.Errorf("consume %s: %w", counterQueue, err)
	}

	return &orderUpConsumer{
		l:         l,
		ch:        ch,
		msgs:      msgs,
		fulfiller: fulfiller,
	}, nil
}

func (c *orderUpConsumer) run(ctx context.Context) {
	defer func() {
		if closeErr := c.ch.Close(); closeErr != nil {
			c.l.Error("close rabbitmq consumer channel: %s", closeErr)
		}
	}()

	c.l.Info(
		"waiting for messages on %s (%s -> %s)",
		counterQueue,
		event.OrdersExchange,
		event.OrderUpRoutingKey,
	)

	for msg := range c.msgs {
		c.handleDelivery(ctx, &msg)
	}
}

func (c *orderUpConsumer) handleDelivery(
	ctx context.Context,
	msg *amqp.Delivery,
) {
	var ev event.OrderUp

	if err := json.Unmarshal(msg.Body, &ev); err != nil {
		c.l.Error("unmarshal event (%s): %s", msg.RoutingKey, err)
		c.nack(msg, false)

		return
	}

	if err := c.fulfiller.FulfillLineItem(
		ctx,
		ev.OrderID,
		ev.LineItemID,
	); err != nil {
		c.handleFulfillError(msg, &ev, err)

		return
	}

	c.l.Info(
		"fulfilled line item (%s): order_id=%s line_item_id=%s name=%s",
		msg.RoutingKey, ev.OrderID, ev.LineItemID, ev.Name,
	)

	if ackErr := msg.Ack(false); ackErr != nil {
		c.l.Error("ack message: %s", ackErr)
	}
}

func (c *orderUpConsumer) handleFulfillError(
	msg *amqp.Delivery,
	ev *event.OrderUp,
	err error,
) {
	_, lineItemNotFound := errors.AsType[*entity.LineItemNotFoundError](err)
	if lineItemNotFound || errors.Is(err, entity.ErrOrderNotFound) {
		c.l.Warn("discarding event (%s): %s", msg.RoutingKey, err)
		c.nack(msg, false)

		return
	}

	if !errors.Is(err, context.Canceled) {
		c.l.Error(
			"fulfill line item (%s): order_id=%s line_item_id=%s: %s",
			msg.RoutingKey, ev.OrderID, ev.LineItemID, err,
		)
	}

	c.nack(msg, true)
}

func (c *orderUpConsumer) nack(msg *amqp.Delivery, requeue bool) {
	if nackErr := msg.Nack(false, requeue); nackErr != nil {
		c.l.Error("nack message: %s", nackErr)
	}
}
