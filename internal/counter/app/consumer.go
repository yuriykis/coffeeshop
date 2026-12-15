package app

import (
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/yuriykis/coffeeshop/internal/event"
)

func (a *App) startOrderUpConsumer(
	ctx context.Context,
	conn *amqp.Connection,
) (<-chan struct{}, error) {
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
			a.l.Error("close rabbitmq consumer channel: %s", closeErr)
		}

		return nil, fmt.Errorf("consume %s: %w", counterQueue, err)
	}

	a.l.Info(
		"waiting for messages on %s (%s -> %s)",
		counterQueue,
		event.OrdersExchange,
		event.OrderUpRoutingKey,
	)

	done := make(chan struct{})

	go func() {
		defer close(done)
		defer func() {
			if closeErr := ch.Close(); closeErr != nil {
				a.l.Error("close rabbitmq consumer channel: %s", closeErr)
			}
		}()

		for msg := range msgs {
			a.handleOrderUpDelivery(&msg)
		}
	}()

	return done, nil
}

func (a *App) handleOrderUpDelivery(msg *amqp.Delivery) {
	var ev event.OrderUp

	err := json.Unmarshal(msg.Body, &ev)
	if err != nil {
		a.l.Error("unmarshal event (%s): %s", msg.RoutingKey, err)

		if nackErr := msg.Nack(false, false); nackErr != nil {
			a.l.Error("nack message: %s", nackErr)
		}

		return
	}

	a.l.Info(
		"received event (%s): order_id=%s line_item_id=%s name=%s",
		msg.RoutingKey, ev.OrderID, ev.LineItemID, ev.Name,
	)

	if ackErr := msg.Ack(false); ackErr != nil {
		a.l.Error("ack message: %s", ackErr)
	}
}
