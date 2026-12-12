package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/yuriykis/coffeeshop/internal/counter/config"
	"github.com/yuriykis/coffeeshop/internal/counter/entity"
	"github.com/yuriykis/coffeeshop/internal/event"
	"github.com/yuriykis/coffeeshop/pkg/logger"
	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
	counterv1 "github.com/yuriykis/coffeeshop/proto/counter/v1"
	productv1 "github.com/yuriykis/coffeeshop/proto/product/v1"
)

const (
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

// Run connects to RabbitMQ and ProductService, then serves gRPC until ctx is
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

	err = declareExchange(conn)
	if err != nil {
		return err
	}

	productConn, err := grpc.NewClient(
		a.cfg.ProductClient.URL,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("create product grpc client: %w", err)
	}

	defer func() {
		if closeErr := productConn.Close(); closeErr != nil {
			a.l.Error("close product grpc connection: %s", closeErr)
		}
	}()

	return a.serveGRPC(
		ctx,
		conn,
		productv1.NewProductServiceClient(productConn),
	)
}

func (a *App) serveGRPC(
	ctx context.Context,
	rabbitConn *amqp.Connection,
	productClient productv1.ProductServiceClient,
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
		conn, err := amqp.Dial(a.cfg.RabbitMQ.URL)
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

func declareExchange(conn *amqp.Connection) error {
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open rabbitmq channel: %w", err)
	}

	defer func() { _ = ch.Close() }()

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

	return nil
}

type counterServer struct {
	counterv1.UnimplementedCounterServiceServer

	l             *logger.Logger
	rabbitConn    *amqp.Connection
	productClient productv1.ProductServiceClient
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

	order, err := s.buildOrder(ctx, req)
	if err != nil {
		return nil, err
	}

	s.l.Info("order created: id=%s items=%d", order.ID, len(order.LineItems))

	err = s.publishBaristaEvents(ctx, order)
	if err != nil {
		return nil, err
	}

	return &counterv1.PlaceOrderResponse{}, nil
}

func (s *counterServer) buildOrder(
	ctx context.Context,
	req *counterv1.PlaceOrderRequest,
) (*entity.Order, error) {
	loyaltyMemberID, err := uuid.Parse(req.GetLoyaltyMemberId())
	if err != nil {
		return nil, status.Errorf(
			codes.InvalidArgument,
			"invalid loyalty_member_id: %v",
			err,
		)
	}

	order := entity.NewOrder(
		req.GetOrderSource(),
		loyaltyMemberID,
		commonv1.Status_STATUS_IN_PROGRESS,
	)

	itemTypes := collectItemTypes(req.GetBaristaItems(), req.GetKitchenItems())
	if len(itemTypes) == 0 {
		return order, nil
	}

	resp, err := s.productClient.GetItemsByType(
		ctx,
		&productv1.GetItemsByTypeRequest{
			ItemTypes: itemTypes,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("get items from product service: %w", err)
	}

	catalog := make(map[commonv1.ItemType]*productv1.Item, len(resp.GetItems()))
	for _, item := range resp.GetItems() {
		catalog[item.GetType()] = item
	}

	appendLineItems(order, req.GetBaristaItems(), catalog, true)
	appendLineItems(order, req.GetKitchenItems(), catalog, false)

	return order, nil
}

func collectItemTypes(
	baristaItems, kitchenItems []*counterv1.CommandItem,
) []commonv1.ItemType {
	seen := make(
		map[commonv1.ItemType]struct{},
		len(baristaItems)+len(kitchenItems),
	)
	types := make([]commonv1.ItemType, 0, len(baristaItems)+len(kitchenItems))

	groups := [][]*counterv1.CommandItem{baristaItems, kitchenItems}
	for _, group := range groups {
		for _, item := range group {
			t := item.GetItemType()
			if _, ok := seen[t]; ok {
				continue
			}

			seen[t] = struct{}{}
			types = append(types, t)
		}
	}

	return types
}

func appendLineItems(
	order *entity.Order,
	items []*counterv1.CommandItem,
	catalog map[commonv1.ItemType]*productv1.Item,
	isBarista bool,
) {
	for _, cmdItem := range items {
		product, ok := catalog[cmdItem.GetItemType()]
		if !ok {
			continue
		}

		order.LineItems = append(order.LineItems, entity.NewLineItem(
			product.GetType(),
			product.GetName(),
			product.GetPrice(),
			commonv1.Status_STATUS_IN_PROGRESS,
			isBarista,
		))
	}
}

func (s *counterServer) publishBaristaEvents(
	ctx context.Context,
	order *entity.Order,
) error {
	ch, err := s.rabbitConn.Channel()
	if err != nil {
		return fmt.Errorf("open rabbitmq channel: %w", err)
	}

	defer func() {
		if closeErr := ch.Close(); closeErr != nil {
			s.l.Error("close rabbitmq channel: %s", closeErr)
		}
	}()

	for _, item := range order.LineItems {
		if !item.IsBaristaOrder {
			continue
		}

		body, err := json.Marshal(event.BaristaOrdered{
			OrderID:    order.ID,
			LineItemID: item.ID,
			ItemType:   item.ItemType,
			Name:       item.Name,
			Price:      item.Price,
		})
		if err != nil {
			return fmt.Errorf("marshal barista event: %w", err)
		}

		err = ch.PublishWithContext(
			ctx,
			event.OrdersExchange,
			event.BaristaOrderedRoutingKey,
			false,
			false,
			amqp.Publishing{
				ContentType: "application/json",
				Body:        body,
			},
		)
		if err != nil {
			return fmt.Errorf("publish barista event: %w", err)
		}

		s.l.Info(
			"published event to %s (%s): %s",
			event.OrdersExchange,
			event.BaristaOrderedRoutingKey,
			body,
		)
	}

	return nil
}
