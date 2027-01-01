package entity_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/yuriykis/coffeeshop/internal/counter/entity"
)

const (
	latteName     = "LATTE"
	croissantName = "CROISSANT"
)

func newTestOrder(items int) *entity.Order {
	order := entity.NewOrder(
		entity.OrderSourceCounter,
		uuid.New(),
		entity.StatusInProgress,
	)

	for range items {
		order.LineItems = append(order.LineItems, entity.NewLineItem(
			entity.ItemTypeLatte,
			latteName,
			4.5,
			entity.StatusInProgress,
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
	if got != entity.StatusFulfilled {
		t.Errorf("first item status = %v, want FULFILLED", got)
	}

	if got := order.OrderStatus; got != entity.StatusInProgress {
		t.Errorf("order status after 1 of 2 items = %v, want IN_PROGRESS", got)
	}

	if err := order.FulfillLineItem(order.LineItems[1].ID); err != nil {
		t.Fatalf("fulfill second item: %v", err)
	}

	if got := order.OrderStatus; got != entity.StatusFulfilled {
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

	if got := order.OrderStatus; got != entity.StatusInProgress {
		t.Errorf("order status = %v, want unchanged IN_PROGRESS", got)
	}
}

func testCatalog() entity.Catalog {
	return entity.Catalog{
		entity.ItemTypeLatte: {
			Name:  latteName,
			Price: 4.5,
		},
		entity.ItemTypeCroissant: {
			Name:  croissantName,
			Price: 3.25,
		},
	}
}

func TestPlaceOrderBuildsOrderInProgressFromCatalog(t *testing.T) {
	t.Parallel()

	items := []entity.OrderedItem{
		{ItemType: entity.ItemTypeLatte, IsBarista: true},
		{ItemType: entity.ItemTypeCroissant, IsBarista: false},
	}

	order, err := entity.PlaceOrder(
		entity.OrderSourceCounter,
		uuid.New(),
		items,
		testCatalog(),
	)
	if err != nil {
		t.Fatalf("place order: %v", err)
	}

	if got := order.OrderStatus; got != entity.StatusInProgress {
		t.Errorf("order status = %v, want IN_PROGRESS", got)
	}

	want := []entity.LineItem{
		{
			ItemType:       entity.ItemTypeLatte,
			Name:           latteName,
			Price:          4.5,
			ItemStatus:     entity.StatusInProgress,
			IsBaristaOrder: true,
		},
		{
			ItemType:   entity.ItemTypeCroissant,
			Name:       croissantName,
			Price:      3.25,
			ItemStatus: entity.StatusInProgress,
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
		entity.OrderSourceCounter,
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
		{ItemType: entity.ItemTypeLatte, IsBarista: true},
		{ItemType: entity.ItemTypeEspresso, IsBarista: true},
	}

	_, err := entity.PlaceOrder(
		entity.OrderSourceCounter,
		uuid.New(),
		items,
		testCatalog(),
	)

	var unknown *entity.UnknownProductError
	if !errors.As(err, &unknown) {
		t.Fatalf("err = %v, want *UnknownProductError", err)
	}

	if unknown.ItemType != entity.ItemTypeEspresso {
		t.Errorf("unknown item type = %v, want ESPRESSO", unknown.ItemType)
	}
}
