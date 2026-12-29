package usecase_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/yuriykis/coffeeshop/internal/counter/entity"
	"github.com/yuriykis/coffeeshop/internal/counter/usecase"
	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
)

const latteName = "LATTE"

var (
	errProductDown  = errors.New("product service is down")
	errDatabaseDown = errors.New("database is down")
)

// fakeOrders records the orders it was asked to create. Any other repository
// call panics.
type fakeOrders struct {
	usecase.OrderRepository

	err     error
	created []*entity.Order
}

func (f *fakeOrders) Create(_ context.Context, order *entity.Order) error {
	if f.err != nil {
		return f.err
	}

	f.created = append(f.created, order)

	return nil
}

func assertNothingCreated(t *testing.T, orders *fakeOrders) {
	t.Helper()

	if len(orders.created) != 0 {
		t.Errorf("created %d orders, want 0", len(orders.created))
	}
}

// fakeCatalog returns a fixed catalog and records what it was asked for.
type fakeCatalog struct {
	catalog entity.Catalog
	err     error
	asked   []commonv1.ItemType
}

func (f *fakeCatalog) Catalog(
	_ context.Context,
	itemTypes []commonv1.ItemType,
) (entity.Catalog, error) {
	f.asked = itemTypes

	return f.catalog, f.err
}

func latteCatalog() *fakeCatalog {
	return &fakeCatalog{catalog: entity.Catalog{
		commonv1.ItemType_ITEM_TYPE_LATTE: {Name: latteName, Price: 4.5},
	}}
}

func placeOrder(
	t *testing.T,
	orders *fakeOrders,
	catalog *fakeCatalog,
	itemTypes ...commonv1.ItemType,
) (*entity.Order, error) {
	t.Helper()

	items := make([]entity.OrderedItem, 0, len(itemTypes))
	for _, itemType := range itemTypes {
		items = append(items, entity.OrderedItem{
			ItemType:  itemType,
			IsBarista: true,
		})
	}

	return usecase.NewOrderService(orders, catalog).PlaceOrder(
		t.Context(),
		commonv1.OrderSource_ORDER_SOURCE_COUNTER,
		uuid.New(),
		items,
	)
}

func TestPlaceOrderUsesProductCatalog(t *testing.T) {
	t.Parallel()

	latte := commonv1.ItemType_ITEM_TYPE_LATTE
	catalog := latteCatalog()
	orders := &fakeOrders{}

	order, err := placeOrder(t, orders, catalog, latte, latte)
	if err != nil {
		t.Fatalf("place order: %v", err)
	}

	if want := []commonv1.ItemType{latte}; !slices.Equal(catalog.asked, want) {
		t.Errorf("asked catalog for %v, want %v", catalog.asked, want)
	}

	if !slices.Equal(orders.created, []*entity.Order{order}) {
		t.Errorf("created = %v, want only the returned order", orders.created)
	}

	if len(order.LineItems) != 2 {
		t.Fatalf("line items = %d, want 2", len(order.LineItems))
	}

	for i, item := range order.LineItems {
		if item.Name != latteName || item.Price != 4.5 {
			t.Errorf("line item %d = %+v, want catalog name and price", i, item)
		}
	}
}

func TestPlaceOrderWithoutItems(t *testing.T) {
	t.Parallel()

	orders := &fakeOrders{}

	_, err := placeOrder(t, orders, latteCatalog())
	if !errors.Is(err, entity.ErrEmptyOrder) {
		t.Fatalf("err = %v, want ErrEmptyOrder", err)
	}

	assertNothingCreated(t, orders)
}

func TestPlaceOrderWithUnknownProduct(t *testing.T) {
	t.Parallel()

	orders := &fakeOrders{}

	_, err := placeOrder(
		t,
		orders,
		latteCatalog(),
		commonv1.ItemType_ITEM_TYPE_ESPRESSO,
	)

	var unknown *entity.UnknownProductError
	if !errors.As(err, &unknown) {
		t.Fatalf("err = %v, want *UnknownProductError", err)
	}

	assertNothingCreated(t, orders)
}

func TestPlaceOrderWhenCatalogFails(t *testing.T) {
	t.Parallel()

	orders := &fakeOrders{}

	_, err := placeOrder(
		t,
		orders,
		&fakeCatalog{err: errProductDown},
		commonv1.ItemType_ITEM_TYPE_LATTE,
	)
	if !errors.Is(err, errProductDown) {
		t.Fatalf("err = %v, want errProductDown", err)
	}

	assertNothingCreated(t, orders)
}

func TestPlaceOrderWhenStoringFails(t *testing.T) {
	t.Parallel()

	_, err := placeOrder(
		t,
		&fakeOrders{err: errDatabaseDown},
		latteCatalog(),
		commonv1.ItemType_ITEM_TYPE_LATTE,
	)
	if !errors.Is(err, errDatabaseDown) {
		t.Fatalf("err = %v, want errDatabaseDown", err)
	}
}
