package app

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/yuriykis/coffeeshop/internal/counter/config"
	productgrpc "github.com/yuriykis/coffeeshop/internal/counter/infra/grpc"
	"github.com/yuriykis/coffeeshop/internal/counter/repo"
	"github.com/yuriykis/coffeeshop/internal/counter/usecase"
	"github.com/yuriykis/coffeeshop/internal/event"
	"github.com/yuriykis/coffeeshop/pkg/logger"
	counterv1 "github.com/yuriykis/coffeeshop/proto/counter/v1"
	productv1 "github.com/yuriykis/coffeeshop/proto/product/v1"
)

const (
	counterQueue     = "counter_orders"
	connRetryCount   = 5
	connRetryBackoff = 2 * time.Second
)

type App struct {
	l   *logger.Logger
	cfg *config.Config
}

func New(l *logger.Logger, cfg *config.Config) *App {
	return &App{l: l, cfg: cfg}
}

// Run connects to Postgres and applies pending migrations, connects to
// RabbitMQ and ProductService, then serves gRPC
// until ctx is canceled.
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

	err = a.setupRabbitMQ(conn)
	if err != nil {
		return err
	}

	productConn, err := a.connectToProduct()
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := productConn.Close(); closeErr != nil {
			a.l.Error("close product grpc connection: %s", closeErr)
		}
	}()

	orderRepo := repo.NewOrderRepo(pool)
	catalog := productgrpc.NewProductCatalog(productConn)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	orders := usecase.NewOrderService(orderRepo, catalog)

	consumer, err := newOrderUpConsumer(runCtx, a.l, conn, orders)
	if err != nil {
		return err
	}

	var wg sync.WaitGroup
	wg.Go(func() {
		consumer.run(runCtx)
	})

	err = a.serveGRPC(
		runCtx,
		conn,
		productv1.NewProductServiceClient(productConn),
		orderRepo,
	)

	cancel()
	wg.Wait()

	return err
}

func (a *App) serveGRPC(
	ctx context.Context,
	rabbitConn *amqp.Connection,
	productClient productv1.ProductServiceClient,
	orderRepo orderRepository,
) error {
	addr := net.JoinHostPort(a.cfg.Host, a.cfg.Port)

	lis, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	srv := grpc.NewServer()
	counterv1.RegisterCounterServiceServer(srv, &counterServer{
		l:             a.l,
		rabbitConn:    rabbitConn,
		productClient: productClient,
		orderRepo:     orderRepo,
	})

	stop := context.AfterFunc(ctx, func() {
		a.l.Info("shutting down")
		srv.GracefulStop()
	})
	defer stop()

	a.l.Info("grpc server start at %s", lis.Addr())

	err = srv.Serve(lis)
	if err != nil {
		return fmt.Errorf("grpc server: %w", err)
	}

	return nil
}

// connectToProduct creates the gRPC client connection to ProductService.
func (a *App) connectToProduct() (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(
		a.cfg.ProductClient.URL,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("create product grpc client: %w", err)
	}

	return conn, nil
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

func (a *App) connectToRabbit(ctx context.Context) (*amqp.Connection, error) {
	var lastErr error

	for attempt := range connRetryCount {
		conn, err := amqp.Dial(a.cfg.RabbitMQ.URL)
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

func (a *App) setupRabbitMQ(conn *amqp.Connection) error {
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open rabbitmq channel: %w", err)
	}

	defer func() {
		if closeErr := ch.Close(); closeErr != nil {
			a.l.Error("close rabbitmq channel: %s", closeErr)
		}
	}()

	err = ch.ExchangeDeclare(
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
		counterQueue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("declare queue %s: %w", counterQueue, err)
	}

	err = ch.QueueBind(
		counterQueue,
		event.OrderUpRoutingKey,
		event.OrdersExchange,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf(
			"bind queue %s to %s (%s): %w",
			counterQueue,
			event.OrdersExchange,
			event.OrderUpRoutingKey,
			err,
		)
	}

	return nil
}
