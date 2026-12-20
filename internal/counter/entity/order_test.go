package entity_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/yuriykis/coffeeshop/internal/counter/entity"
	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
)

const (
	latteName     = "LATTE"
	croissantName = "CROISSANT"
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
			latteName,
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

func testCatalog() entity.Catalog {
	return entity.Catalog{
		commonv1.ItemType_ITEM_TYPE_LATTE: {
			Name:  latteName,
			Price: 4.5,
		},
		commonv1.ItemType_ITEM_TYPE_CROISSANT: {
			Name:  croissantName,
			Price: 3.25,
		},
	}
}

func TestPlaceOrderBuildsOrderInProgressFromCatalog(t *testing.T) {
	t.Parallel()

	items := []entity.OrderedItem{
		{ItemType: commonv1.ItemType_ITEM_TYPE_LATTE, IsBarista: true},
		{ItemType: commonv1.ItemType_ITEM_TYPE_CROISSANT, IsBarista: false},
	}

	order, err := entity.PlaceOrder(
		commonv1.OrderSource_ORDER_SOURCE_COUNTER,
		uuid.New(),
		items,
		testCatalog(),
	)
	if err != nil {
		t.Fatalf("place order: %v", err)
	}

	if got := order.OrderStatus; got != commonv1.Status_STATUS_IN_PROGRESS {
		t.Errorf("order status = %v, want IN_PROGRESS", got)
	}

	want := []entity.LineItem{
		{
			ItemType:       commonv1.ItemType_ITEM_TYPE_LATTE,
			Name:           latteName,
			Price:          4.5,
			ItemStatus:     commonv1.Status_STATUS_IN_PROGRESS,
			IsBaristaOrder: true,
		},
		{
			ItemType:   commonv1.ItemType_ITEM_TYPE_CROISSANT,
			Name:       croissantName,
			Price:      3.25,
			ItemStatus: commonv1.Status_STATUS_IN_PROGRESS,
		},
	}

	if len(order.LineItems) != len(want) {
		t.Fatalf("line items = %d, want %d", len(order.LineItems), len(want))
	}

	for i := range want {
		got := order.LineItems[i]
		got.ID = uuid.Nil

		if got != want[i] {
			t.Errorf("line item %d = %+v, want %+v", i, got, want[i])
		}
	}
}

func TestPlaceOrderWithoutItems(t *testing.T) {
	t.Parallel()

	_, err := entity.PlaceOrder(
		commonv1.OrderSource_ORDER_SOURCE_COUNTER,
		uuid.New(),
		nil,
		testCatalog(),
	)
	if !errors.Is(err, entity.ErrEmptyOrder) {
		t.Fatalf("err = %v, want ErrEmptyOrder", err)
	}
}

func TestPlaceOrderWithUnknownProduct(t *testing.T) {
	t.Parallel()

	items := []entity.OrderedItem{
		{ItemType: commonv1.ItemType_ITEM_TYPE_LATTE, IsBarista: true},
		{ItemType: commonv1.ItemType_ITEM_TYPE_ESPRESSO, IsBarista: true},
	}

	_, err := entity.PlaceOrder(
		commonv1.OrderSource_ORDER_SOURCE_COUNTER,
		uuid.New(),
		items,
		testCatalog(),
	)

	var unknown *entity.UnknownProductError
	if !errors.As(err, &unknown) {
		t.Fatalf("err = %v, want *UnknownProductError", err)
	}

	if unknown.ItemType != commonv1.ItemType_ITEM_TYPE_ESPRESSO {
		t.Errorf("unknown item type = %v, want ESPRESSO", unknown.ItemType)
	}
}
