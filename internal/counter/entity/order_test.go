package entity_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/yuriykis/coffeeshop/internal/counter/entity"
	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
)

func newTestOrder(items int) *entity.Order {
	order := entity.NewOrder(
		commonv1.OrderSource_ORDER_SOURCE_COUNTER,
		uuid.New(),
		commonv1.Status_STATUS_IN_PROGRESS,
	)

	for range items {
		order.LineItems = append(order.LineItems, entity.NewLineItem(
			commonv1.ItemType_ITEM_TYPE_LATTE,
			"LATTE",
			4.5,
			commonv1.Status_STATUS_IN_PROGRESS,
			true,
		))
	}

	return order
}

func TestFulfillLineItemKeepsOrderInProgressUntilAllItemsAreFulfilled(
	t *testing.T,
) {
	t.Parallel()

	order := newTestOrder(2)

	if err := order.FulfillLineItem(order.LineItems[0].ID); err != nil {
		t.Fatalf("fulfill first item: %v", err)
	}

	got := order.LineItems[0].ItemStatus
	if got != commonv1.Status_STATUS_FULFILLED {
		t.Errorf("first item status = %v, want FULFILLED", got)
	}

	if got := order.OrderStatus; got != commonv1.Status_STATUS_IN_PROGRESS {
		t.Errorf("order status after 1 of 2 items = %v, want IN_PROGRESS", got)
	}

	if err := order.FulfillLineItem(order.LineItems[1].ID); err != nil {
		t.Fatalf("fulfill second item: %v", err)
	}

	if got := order.OrderStatus; got != commonv1.Status_STATUS_FULFILLED {
		t.Errorf("order status after all items = %v, want FULFILLED", got)
	}
}

func TestFulfillLineItemUnknownItem(t *testing.T) {
	t.Parallel()

	order := newTestOrder(1)

	err := order.FulfillLineItem(uuid.New())

	var notFound *entity.LineItemNotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("err = %v, want *LineItemNotFoundError", err)
	}

	if got := order.OrderStatus; got != commonv1.Status_STATUS_IN_PROGRESS {
		t.Errorf("order status = %v, want unchanged IN_PROGRESS", got)
	}
}
