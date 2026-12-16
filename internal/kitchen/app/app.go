package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/yuriykis/coffeeshop/internal/event"
	"github.com/yuriykis/coffeeshop/internal/kitchen/config"
	"github.com/yuriykis/coffeeshop/pkg/logger"
)

const (
	kitchenQueue       = "kitchen_orders"
	rabbitRetryCount   = 5
	rabbitRetryBackoff = 2 * time.Second
	prepDuration       = 2 * time.Second
)

type App struct {
	l   *logger.Logger
	cfg *config.Config
}

func New(l *logger.Logger, cfg *config.Config) *App {
	return &App{l: l, cfg: cfg}
}

// Run connects to RabbitMQ and consumes kitchen order events until ctx is
// canceled.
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

	consumeCh, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open rabbitmq consumer channel: %w", err)
	}

	defer a.closeChannel(consumeCh, "consumer")

	pubCh, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open rabbitmq publisher channel: %w", err)
	}

	defer a.closeChannel(pubCh, "publisher")

	err = setupQueue(consumeCh)
	if err != nil {
		return err
	}

	msgs, err := consumeCh.ConsumeWithContext(
		ctx,
		kitchenQueue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("consume %s: %w", kitchenQueue, err)
	}

	a.l.Info(
		"waiting for messages on %s (%s -> %s)",
		kitchenQueue,
		event.OrdersExchange,
		event.KitchenOrderedRoutingKey,
	)

	for msg := range msgs {
		a.handleDelivery(ctx, pubCh, &msg)
	}

	a.l.Info("shutting down")

	return nil
}

func (a *App) closeChannel(ch *amqp.Channel, role string) {
	if err := ch.Close(); err != nil {
		a.l.Error("close rabbitmq %s channel: %s", role, err)
	}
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
		a.l.Warn(
			"rabbitmq not ready (attempt %d/%d): %s",
			attempt+1,
			rabbitRetryCount,
			err,
		)

		timer := time.NewTimer(rabbitRetryBackoff)
		select {
		case <-ctx.Done():
			timer.Stop()

			return nil, fmt.Errorf("connect to rabbitmq: %w", ctx.Err())
		case <-timer.C:
		}
	}

	return nil, fmt.Errorf(
		"connect to rabbitmq after %d attempts: %w",
		rabbitRetryCount,
		lastErr,
	)
}

func setupQueue(ch *amqp.Channel) error {
	err := ch.ExchangeDeclare(
		event.OrdersExchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("declare exchange %s: %w", event.OrdersExchange, err)
	}

	_, err = ch.QueueDeclare(
		kitchenQueue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("declare queue %s: %w", kitchenQueue, err)
	}

	err = ch.QueueBind(
		kitchenQueue,
		event.KitchenOrderedRoutingKey,
		event.OrdersExchange,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf(
			"bind queue %s to %s (%s): %w",
			kitchenQueue,
			event.OrdersExchange,
			event.KitchenOrderedRoutingKey,
			err,
		)
	}

	return nil
}

func (a *App) handleDelivery(
	ctx context.Context,
	pubCh *amqp.Channel,
	msg *amqp.Delivery,
) {
	var ev event.KitchenOrdered

	if err := json.Unmarshal(msg.Body, &ev); err != nil {
		a.l.Error("unmarshal event (%s): %s", msg.RoutingKey, err)
		a.nack(msg, false)

		return
	}

	a.l.Info(
		"received event (%s): order_id=%s line_item_id=%s name=%s price=%.2f",
		msg.RoutingKey, ev.OrderID, ev.LineItemID, ev.Name, ev.Price,
	)

	if err := prepareFood(ctx); err != nil {
		a.nack(msg, true)

		return
	}

	if err := a.publishOrderUp(ctx, pubCh, &ev); err != nil {
		if !errors.Is(err, context.Canceled) {
			a.l.Error(
				"publish order up: order_id=%s line_item_id=%s: %s",
				ev.OrderID, ev.LineItemID, err,
			)
		}

		a.nack(msg, true)

		return
	}

	if ackErr := msg.Ack(false); ackErr != nil {
		a.l.Error("ack message: %s", ackErr)
	}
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

func (a *App) publishOrderUp(
	ctx context.Context,
	ch *amqp.Channel,
	ev *event.KitchenOrdered,
) error {
	body, err := json.Marshal(event.OrderUp{
		OrderID:    ev.OrderID,
		LineItemID: ev.LineItemID,
		ItemType:   ev.ItemType,
		Name:       ev.Name,
	})
	if err != nil {
		return fmt.Errorf("marshal order up event: %w", err)
	}

	err = ch.PublishWithContext(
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

	a.l.Info(
		"published event to %s (%s): %s",
		event.OrdersExchange,
		event.OrderUpRoutingKey,
		body,
	)

	return nil
}

func (a *App) nack(msg *amqp.Delivery, requeue bool) {
	if nackErr := msg.Nack(false, requeue); nackErr != nil {
		a.l.Error("nack message: %s", nackErr)
	}
}
