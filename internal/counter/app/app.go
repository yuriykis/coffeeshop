package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"

	"github.com/yuriykis/coffeeshop/internal/counter/config"
	"github.com/yuriykis/coffeeshop/pkg/logger"
	counterv1 "github.com/yuriykis/coffeeshop/proto/counter/v1"
)

const (
	ordersExchange     = "orders_topic"
	ordersRoutingKey   = "orders.placed"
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

// Run connects to RabbitMQ and serves gRPC until ctx is canceled, then stops gracefully.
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

	err = declareExchange(conn)
	if err != nil {
		return err
	}

	addr := net.JoinHostPort(a.cfg.Host, a.cfg.Port)

	lis, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	srv := grpc.NewServer()
	counterv1.RegisterCounterServiceServer(srv, &counterServer{
		l:          a.l,
		rabbitConn: conn,
	})

	go func() {
		<-ctx.Done()
		a.l.Info("shutting down")
		srv.GracefulStop()
	}()

	a.l.Info("grpc server start at %s", lis.Addr())

	err = srv.Serve(lis)
	if err != nil {
		return fmt.Errorf("grpc server: %w", err)
	}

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

func declareExchange(conn *amqp.Connection) error {
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open rabbitmq channel: %w", err)
	}

	defer func() { _ = ch.Close() }()

	err = ch.ExchangeDeclare(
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

	return nil
}

type orderPlacedEvent struct {
	LoyaltyMemberID string `json:"loyalty_member_id"`
	BaristaItems    int    `json:"barista_items"`
	KitchenItems    int    `json:"kitchen_items"`
}

type counterServer struct {
	counterv1.UnimplementedCounterServiceServer

	l          *logger.Logger
	rabbitConn *amqp.Connection
}

func (s *counterServer) GetListOrderFulfillment(
	_ context.Context, _ *counterv1.GetListOrderFulfillmentRequest,
) (*counterv1.GetListOrderFulfillmentResponse, error) {
	s.l.Info("gRPC: GetListOrderFulfillment")

	return &counterv1.GetListOrderFulfillmentResponse{}, nil
}

func (s *counterServer) PlaceOrder(
	ctx context.Context, req *counterv1.PlaceOrderRequest,
) (*counterv1.PlaceOrderResponse, error) {
	s.l.Info("gRPC: PlaceOrder")

	ch, err := s.rabbitConn.Channel()
	if err != nil {
		return nil, fmt.Errorf("open rabbitmq channel: %w", err)
	}

	defer func() {
		if closeErr := ch.Close(); closeErr != nil {
			s.l.Error("close rabbitmq channel: %s", closeErr)
		}
	}()

	body, err := json.Marshal(orderPlacedEvent{
		LoyaltyMemberID: req.GetLoyaltyMemberId(),
		BaristaItems:    len(req.GetBaristaItems()),
		KitchenItems:    len(req.GetKitchenItems()),
	})
	if err != nil {
		return nil, fmt.Errorf("marshal order event: %w", err)
	}

	err = ch.PublishWithContext(
		ctx,
		ordersExchange,
		ordersRoutingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("publish order event: %w", err)
	}

	s.l.Info("published event to %s (%s): %s", ordersExchange, ordersRoutingKey, body)

	return &counterv1.PlaceOrderResponse{}, nil
}
