package app

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/yuriykis/coffeeshop/internal/barista/config"
	"github.com/yuriykis/coffeeshop/pkg/logger"
)

const (
	ordersExchange     = "orders_topic"
	ordersBindingKey   = "orders.placed"
	baristaQueue       = "barista_orders"
	rabbitRetryCount   = 5
	rabbitRetryBackoff = 2 * time.Second
)

type App struct {
	l   *logger.Logger
	cfg *config.Config
}

func New(l *logger.Logger, cfg *config.Config) *App {
	return &App{l: l, cfg: cfg}
}

// Run connects to RabbitMQ and consumes order events until ctx is canceled.
func (a *App) Run(ctx context.Context) error {
	a.l.Info("Init %s %s", a.cfg.Name, a.cfg.Version)

	conn, err := a.connectToRabbit(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := conn.Close(); closeErr != nil {
			a.l.Error("close rabbitmq connection: %s", closeErr)
		}
	}()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open rabbitmq channel: %w", err)
	}

	defer func() {
		if closeErr := ch.Close(); closeErr != nil {
			a.l.Error("close rabbitmq channel: %s", closeErr)
		}
	}()

	err = setupQueue(ch)
	if err != nil {
		return err
	}

	msgs, err := ch.ConsumeWithContext(
		ctx,
		baristaQueue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("consume %s: %w", baristaQueue, err)
	}

	a.l.Info("waiting for messages on %s (%s -> %s)", baristaQueue, ordersExchange, ordersBindingKey)

	for msg := range msgs {
		a.handleDelivery(&msg)
	}

	a.l.Info("shutting down")

	return nil
}

func (a *App) connectToRabbit(ctx context.Context) (*amqp.Connection, error) {
	var lastErr error

	for attempt := range rabbitRetryCount {
		conn, err := amqp.Dial(a.cfg.URL)
		if err == nil {
			a.l.Info("connected to rabbitmq")

			return conn, nil
		}

		lastErr = err
		a.l.Warn("rabbitmq not ready (attempt %d/%d): %s", attempt+1, rabbitRetryCount, err)

		timer := time.NewTimer(rabbitRetryBackoff)
		select {
		case <-ctx.Done():
			timer.Stop()

			return nil, fmt.Errorf("connect to rabbitmq: %w", ctx.Err())
		case <-timer.C:
		}
	}

	return nil, fmt.Errorf("connect to rabbitmq after %d attempts: %w", rabbitRetryCount, lastErr)
}

func setupQueue(ch *amqp.Channel) error {
	err := ch.ExchangeDeclare(
		ordersExchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("declare exchange %s: %w", ordersExchange, err)
	}

	_, err = ch.QueueDeclare(
		baristaQueue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("declare queue %s: %w", baristaQueue, err)
	}

	err = ch.QueueBind(
		baristaQueue,
		ordersBindingKey,
		ordersExchange,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("bind queue %s to %s (%s): %w", baristaQueue, ordersExchange, ordersBindingKey, err)
	}

	return nil
}

type orderPlacedEvent struct {
	LoyaltyMemberID string `json:"loyalty_member_id"`
	BaristaItems    int    `json:"barista_items"`
	KitchenItems    int    `json:"kitchen_items"`
}

func (a *App) handleDelivery(msg *amqp.Delivery) {
	var ev orderPlacedEvent

	err := json.Unmarshal(msg.Body, &ev)
	if err != nil {
		a.l.Error("unmarshal event (%s): %s", msg.RoutingKey, err)

		if nackErr := msg.Nack(false, false); nackErr != nil {
			a.l.Error("nack message: %s", nackErr)
		}

		return
	}

	a.l.Info(
		"received event (%s): loyalty_member_id=%s barista_items=%d kitchen_items=%d",
		msg.RoutingKey, ev.LoyaltyMemberID, ev.BaristaItems, ev.KitchenItems,
	)

	if ackErr := msg.Ack(false); ackErr != nil {
		a.l.Error("ack message: %s", ackErr)
	}
}
