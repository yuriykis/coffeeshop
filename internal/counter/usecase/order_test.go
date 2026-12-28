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

var errProductDown = errors.New("product service is down")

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

	return usecase.NewOrderService(nil, catalog).PlaceOrder(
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

	order, err := placeOrder(t, catalog, latte, latte)
	if err != nil {
		t.Fatalf("place order: %v", err)
	}

	if want := []commonv1.ItemType{latte}; !slices.Equal(catalog.asked, want) {
		t.Errorf("asked catalog for %v, want %v", catalog.asked, want)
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

	_, err := placeOrder(t, latteCatalog())
	if !errors.Is(err, entity.ErrEmptyOrder) {
		t.Fatalf("err = %v, want ErrEmptyOrder", err)
	}
}

func TestPlaceOrderWithUnknownProduct(t *testing.T) {
	t.Parallel()

	_, err := placeOrder(
		t,
		latteCatalog(),
		commonv1.ItemType_ITEM_TYPE_ESPRESSO,
	)

	var unknown *entity.UnknownProductError
	if !errors.As(err, &unknown) {
		t.Fatalf("err = %v, want *UnknownProductError", err)
	}
}

func TestPlaceOrderWhenCatalogFails(t *testing.T) {
	t.Parallel()

	_, err := placeOrder(
		t,
		&fakeCatalog{err: errProductDown},
		commonv1.ItemType_ITEM_TYPE_LATTE,
	)
	if !errors.Is(err, errProductDown) {
		t.Fatalf("err = %v, want errProductDown", err)
	}
}
