package app

import (
	"context"
	"encoding/json"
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
	productv1 "github.com/yuriykis/coffeeshop/proto/product/v1"
)

type orderRepository interface {
	Create(ctx context.Context, order *entity.Order) error
	GetAll(ctx context.Context) ([]*entity.Order, error)
}

type counterServer struct {
	counterv1.UnimplementedCounterServiceServer

	l             *logger.Logger
	rabbitConn    *amqp.Connection
	productClient productv1.ProductServiceClient
	orderRepo     orderRepository
}

func (s *counterServer) GetListOrderFulfillment(
	ctx context.Context, _ *counterv1.GetListOrderFulfillmentRequest,
) (*counterv1.GetListOrderFulfillmentResponse, error) {
	s.l.Info("gRPC: GetListOrderFulfillment")

	orders, err := s.orderRepo.GetAll(ctx)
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

	order, err := s.buildOrder(ctx, req)
	if err != nil {
		return nil, err
	}

	err = s.orderRepo.Create(ctx, order)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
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
				ItemType:       item.ItemType,
				Name:           item.Name,
				Price:          item.Price,
				ItemStatus:     item.ItemStatus,
				IsBaristaOrder: item.IsBaristaOrder,
			})
		}

		dtos = append(dtos, &counterv1.OrderDto{
			OrderSource:     order.OrderSource,
			LoyaltyMemberId: order.LoyaltyMemberID.String(),
			OrderStatus:     order.OrderStatus,
			LineItems:       items,
		})
	}

	return dtos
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
			ItemType:   item.ItemType,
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
		ItemType:   item.ItemType,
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
