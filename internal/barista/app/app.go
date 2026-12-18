package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/yuriykis/coffeeshop/internal/barista/config"
	"github.com/yuriykis/coffeeshop/internal/barista/entity"
	"github.com/yuriykis/coffeeshop/internal/barista/repo"
	"github.com/yuriykis/coffeeshop/internal/event"
	"github.com/yuriykis/coffeeshop/pkg/logger"
)

const (
	baristaQueue     = "barista_orders"
	connRetryCount   = 5
	connRetryBackoff = 2 * time.Second
	prepDuration     = 2 * time.Second
)

type orderRepository interface {
	Create(ctx context.Context, order *entity.BaristaOrder) error
}

type App struct {
	l   *logger.Logger
	cfg *config.Config
}

func New(l *logger.Logger, cfg *config.Config) *App {
	return &App{l: l, cfg: cfg}
}

// Run connects to Postgres and applies pending migrations, connects to
// RabbitMQ, then consumes order events until ctx is canceled.
func (a *App) Run(ctx context.Context) error {
	a.l.Info("Init %s %s", a.cfg.Name, a.cfg.Version)

	pool, err := a.setupPostgres(ctx)
	if err != nil {
		return err
	}

	defer pool.Close()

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

	msgs, err := consume(ctx, consumeCh)
	if err != nil {
		return err
	}

	a.l.Info(
		"waiting for messages on %s (%s -> %s)",
		baristaQueue,
		event.OrdersExchange,
		event.BaristaOrderedRoutingKey,
	)

	orderRepo := repo.NewOrderRepo(pool)

	for msg := range msgs {
		a.handleDelivery(ctx, pubCh, orderRepo, &msg)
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

	for attempt := range connRetryCount {
		conn, err := amqp.Dial(a.cfg.URL)
		if err == nil {
			a.l.Info("connected to rabbitmq")

			return conn, nil
		}

		lastErr = err
		a.l.Warn(
			"rabbitmq not ready (attempt %d/%d): %s",
			attempt+1,
			connRetryCount,
			err,
		)

		if err := waitRetry(ctx); err != nil {
			return nil, fmt.Errorf("connect to rabbitmq: %w", err)
		}
	}

	return nil, fmt.Errorf(
		"connect to rabbitmq after %d attempts: %w",
		connRetryCount,
		lastErr,
	)
}

// setupPostgres connects to Postgres and applies pending migrations.
func (a *App) setupPostgres(ctx context.Context) (*pgxpool.Pool, error) {
	pool, err := a.connectToPostgres(ctx)
	if err != nil {
		return nil, err
	}

	err = a.migrate(pool)
	if err != nil {
		pool.Close()

		return nil, err
	}

	return pool, nil
}

func (a *App) connectToPostgres(ctx context.Context) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, a.cfg.Postgres.URL)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	var lastErr error

	for attempt := range connRetryCount {
		lastErr = pool.Ping(ctx)
		if lastErr == nil {
			a.l.Info("connected to postgres")

			return pool, nil
		}

		a.l.Warn(
			"postgres not ready (attempt %d/%d): %s",
			attempt+1,
			connRetryCount,
			lastErr,
		)

		if err := waitRetry(ctx); err != nil {
			pool.Close()

			return nil, fmt.Errorf("connect to postgres: %w", err)
		}
	}

	pool.Close()

	return nil, fmt.Errorf(
		"connect to postgres after %d attempts: %w",
		connRetryCount,
		lastErr,
	)
}

func waitRetry(ctx context.Context) error {
	timer := time.NewTimer(connRetryBackoff)
	select {
	case <-ctx.Done():
		timer.Stop()

		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// consume declares the barista queue and starts consuming from it.
func consume(
	ctx context.Context,
	ch *amqp.Channel,
) (<-chan amqp.Delivery, error) {
	err := setupQueue(ch)
	if err != nil {
		return nil, err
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
		return nil, fmt.Errorf("consume %s: %w", baristaQueue, err)
	}

	return msgs, nil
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
		event.BaristaOrderedRoutingKey,
		event.OrdersExchange,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf(
			"bind queue %s to %s (%s): %w",
			baristaQueue,
			event.OrdersExchange,
			event.BaristaOrderedRoutingKey,
			err,
		)
	}

	return nil
}

func (a *App) handleDelivery(
	ctx context.Context,
	pubCh *amqp.Channel,
	orderRepo orderRepository,
	msg *amqp.Delivery,
) {
	var ev event.BaristaOrdered

	if err := json.Unmarshal(msg.Body, &ev); err != nil {
		a.l.Error("unmarshal event (%s): %s", msg.RoutingKey, err)
		a.nack(msg, false)

		return
	}

	a.l.Info(
		"received event (%s): order_id=%s line_item_id=%s name=%s price=%.2f",
		msg.RoutingKey, ev.OrderID, ev.LineItemID, ev.Name, ev.Price,
	)

	if err := prepareDrink(ctx); err != nil {
		a.nack(msg, true)

		return
	}

	order := entity.NewBaristaOrder(ev.ItemType, ev.Name, time.Now())

	if err := orderRepo.Create(ctx, order); err != nil {
		a.l.Error(
			"save barista order: order_id=%s line_item_id=%s: %s",
			ev.OrderID, ev.LineItemID, err,
		)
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

func (a *App) publishOrderUp(
	ctx context.Context,
	ch *amqp.Channel,
	ev *event.BaristaOrdered,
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
