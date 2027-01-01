package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/yuriykis/coffeeshop/internal/counter/entity"
	"github.com/yuriykis/coffeeshop/internal/event"
	"github.com/yuriykis/coffeeshop/pkg/logger"
	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
	counterv1 "github.com/yuriykis/coffeeshop/proto/counter/v1"
)

type orderPlacer interface {
	PlaceOrder(
		ctx context.Context,
		orderSource entity.OrderSource,
		loyaltyMemberID uuid.UUID,
		items []entity.OrderedItem,
	) (*entity.Order, error)
}

type orderLister interface {
	GetAll(ctx context.Context) ([]*entity.Order, error)
}

type counterServer struct {
	counterv1.UnimplementedCounterServiceServer

	l          *logger.Logger
	rabbitConn *amqp.Connection
	placer     orderPlacer
	lister     orderLister
}

func (s *counterServer) GetListOrderFulfillment(
	ctx context.Context, _ *counterv1.GetListOrderFulfillmentRequest,
) (*counterv1.GetListOrderFulfillmentResponse, error) {
	s.l.Info("gRPC: GetListOrderFulfillment")

	orders, err := s.lister.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	return &counterv1.GetListOrderFulfillmentResponse{
		Orders: ordersToProto(orders),
	}, nil
}

func (s *counterServer) PlaceOrder(
	ctx context.Context, req *counterv1.PlaceOrderRequest,
) (*counterv1.PlaceOrderResponse, error) {
	s.l.Info("gRPC: PlaceOrder")

	loyaltyMemberID, err := uuid.Parse(req.GetLoyaltyMemberId())
	if err != nil {
		return nil, status.Errorf(
			codes.InvalidArgument,
			"invalid loyalty_member_id: %v",
			err,
		)
	}

	order, err := s.placer.PlaceOrder(
		ctx,
		entity.OrderSource(req.GetOrderSource()),
		loyaltyMemberID,
		orderedItems(req),
	)
	if err != nil {
		return nil, placeOrderError(err)
	}

	s.l.Info("order created: id=%s items=%d", order.ID, len(order.LineItems))

	err = s.publishOrderEvents(ctx, order)
	if err != nil {
		return nil, err
	}

	return &counterv1.PlaceOrderResponse{}, nil
}

func ordersToProto(orders []*entity.Order) []*counterv1.OrderDto {
	dtos := make([]*counterv1.OrderDto, 0, len(orders))

	for _, order := range orders {
		items := make([]*counterv1.LineItemDto, 0, len(order.LineItems))
		for _, item := range order.LineItems {
			items = append(items, &counterv1.LineItemDto{
				ItemType:       commonv1.ItemType(item.ItemType),
				Name:           item.Name,
				Price:          item.Price,
				ItemStatus:     commonv1.Status(item.ItemStatus),
				IsBaristaOrder: item.IsBaristaOrder,
			})
		}

		dtos = append(dtos, &counterv1.OrderDto{
			OrderSource:     commonv1.OrderSource(order.OrderSource),
			LoyaltyMemberId: order.LoyaltyMemberID.String(),
			OrderStatus:     commonv1.Status(order.OrderStatus),
			LineItems:       items,
		})
	}

	return dtos
}

// orderedItems translates the items of a request into the domain's terms.
func orderedItems(req *counterv1.PlaceOrderRequest) []entity.OrderedItem {
	items := make(
		[]entity.OrderedItem,
		0,
		len(req.GetBaristaItems())+len(req.GetKitchenItems()),
	)

	for _, item := range req.GetBaristaItems() {
		items = append(items, entity.OrderedItem{
			ItemType:  entity.ItemType(item.GetItemType()),
			IsBarista: true,
		})
	}

	for _, item := range req.GetKitchenItems() {
		items = append(items, entity.OrderedItem{
			ItemType:  entity.ItemType(item.GetItemType()),
			IsBarista: false,
		})
	}

	return items
}

// placeOrderError reports orders the domain rejects as the client's mistake.
func placeOrderError(err error) error {
	var unknownProduct *entity.UnknownProductError
	if errors.Is(err, entity.ErrEmptyOrder) || errors.As(err, &unknownProduct) {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	return fmt.Errorf("place order: %w", err)
}

func (s *counterServer) publishOrderEvents(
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

	for i := range order.LineItems {
		err = s.publishLineItemEvent(ctx, ch, order.ID, &order.LineItems[i])
		if err != nil {
			return err
		}
	}

	return nil
}

type outboundEvent struct {
	routingKey string
	body       []byte
}

func (s *counterServer) publishLineItemEvent(
	ctx context.Context,
	ch *amqp.Channel,
	orderID uuid.UUID,
	item *entity.LineItem,
) error {
	ev, err := marshalLineItemEvent(orderID, item)
	if err != nil {
		return err
	}

	err = ch.PublishWithContext(
		ctx,
		event.OrdersExchange,
		ev.routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        ev.body,
		},
	)
	if err != nil {
		return fmt.Errorf("publish event (%s): %w", ev.routingKey, err)
	}

	s.l.Info(
		"published event to %s (%s): %s",
		event.OrdersExchange,
		ev.routingKey,
		ev.body,
	)

	return nil
}

func marshalLineItemEvent(
	orderID uuid.UUID,
	item *entity.LineItem,
) (outboundEvent, error) {
	if item.IsBaristaOrder {
		body, err := json.Marshal(event.BaristaOrdered{
			OrderID:    orderID,
			LineItemID: item.ID,
			ItemType:   commonv1.ItemType(item.ItemType),
			Name:       item.Name,
			Price:      item.Price,
		})
		if err != nil {
			return outboundEvent{}, fmt.Errorf("marshal barista event: %w", err)
		}

		return outboundEvent{
			routingKey: event.BaristaOrderedRoutingKey,
			body:       body,
		}, nil
	}

	body, err := json.Marshal(event.KitchenOrdered{
		OrderID:    orderID,
		LineItemID: item.ID,
		ItemType:   commonv1.ItemType(item.ItemType),
		Name:       item.Name,
		Price:      item.Price,
	})
	if err != nil {
		return outboundEvent{}, fmt.Errorf("marshal kitchen event: %w", err)
	}

	return outboundEvent{
		routingKey: event.KitchenOrderedRoutingKey,
		body:       body,
	}, nil
}
