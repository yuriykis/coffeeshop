package app

import (
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/yuriykis/coffeeshop/internal/event"
	"github.com/yuriykis/coffeeshop/pkg/logger"
)

// orderUpPublisher publishes OrderUp events to RabbitMQ.
type orderUpPublisher struct {
	l  *logger.Logger
	ch *amqp.Channel
}

func newOrderUpPublisher(l *logger.Logger, ch *amqp.Channel) *orderUpPublisher {
	return &orderUpPublisher{l: l, ch: ch}
}

// PublishOrderUp sends an OrderUp event to the orders exchange.
func (p *orderUpPublisher) PublishOrderUp(
	ctx context.Context,
	ev event.OrderUp,
) error {
	body, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("marshal order up event: %w", err)
	}

	err = p.ch.PublishWithContext(
		ctx,
		event.OrdersExchange,
		event.OrderUpRoutingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		return fmt.Errorf("publish to %s (%s): %w",
			event.OrdersExchange, event.OrderUpRoutingKey, err)
	}

	p.l.Info(
		"published event to %s (%s): %s",
		event.OrdersExchange,
		event.OrderUpRoutingKey,
		body,
	)

	return nil
}
