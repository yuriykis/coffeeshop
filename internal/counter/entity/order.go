// Package entity is the counter's domain layer: orders and the business rules
// that change them. It knows nothing about the database or transport.
package entity

import (
	"github.com/google/uuid"
)

type Order struct {
	ID              uuid.UUID
	OrderSource     OrderSource
	LoyaltyMemberID uuid.UUID
	OrderStatus     Status
	LineItems       []LineItem
}

type LineItem struct {
	ID             uuid.UUID
	ItemType       ItemType
	Name           string
	Price          float64
	ItemStatus     Status
	IsBaristaOrder bool
}

func NewOrder(
	orderSource OrderSource,
	loyaltyMemberID uuid.UUID,
	orderStatus Status,
) *Order {
	return &Order{
		ID:              uuid.New(),
		OrderSource:     orderSource,
		LoyaltyMemberID: loyaltyMemberID,
		OrderStatus:     orderStatus,
	}
}

func NewLineItem(
	itemType ItemType,
	name string,
	price float64,
	itemStatus Status,
	isBaristaOrder bool,
) LineItem {
	return LineItem{
		ID:             uuid.New(),
		ItemType:       itemType,
		Name:           name,
		Price:          price,
		ItemStatus:     itemStatus,
		IsBaristaOrder: isBaristaOrder,
	}
}

// Product is what the catalog says about an item type right now.
type Product struct {
	Name  string
	Price float64
}

// Catalog maps an item type to its current product data.
type Catalog map[ItemType]Product

// OrderedItem is one thing a customer asked for and who prepares it.
type OrderedItem struct {
	ItemType  ItemType
	IsBarista bool
}

// PlaceOrder creates a new order in progress. Each line item copies its name
// and price from the catalog, so later catalog changes do not affect it.
// An order must have at least one item, and every item must be in the catalog.
func PlaceOrder(
	orderSource OrderSource,
	loyaltyMemberID uuid.UUID,
	items []OrderedItem,
	catalog Catalog,
) (*Order, error) {
	if len(items) == 0 {
		return nil, ErrEmptyOrder
	}

	order := NewOrder(
		orderSource,
		loyaltyMemberID,
		StatusInProgress,
	)

	for _, item := range items {
		product, ok := catalog[item.ItemType]
		if !ok {
			return nil, &UnknownProductError{ItemType: item.ItemType}
		}

		order.LineItems = append(order.LineItems, NewLineItem(
			item.ItemType,
			product.Name,
			product.Price,
			StatusInProgress,
			item.IsBarista,
		))
	}

	return order, nil
}

// FulfillLineItem marks a line item as fulfilled. Once every line item is
// fulfilled, the whole order becomes fulfilled.
func (o *Order) FulfillLineItem(lineItemID uuid.UUID) error {
	item := o.lineItem(lineItemID)
	if item == nil {
		return &LineItemNotFoundError{OrderID: o.ID, LineItemID: lineItemID}
	}

	item.ItemStatus = StatusFulfilled

	if o.allLineItemsFulfilled() {
		o.OrderStatus = StatusFulfilled
	}

	return nil
}

func (o *Order) lineItem(id uuid.UUID) *LineItem {
	for i := range o.LineItems {
		if o.LineItems[i].ID == id {
			return &o.LineItems[i]
		}
	}

	return nil
}

func (o *Order) allLineItemsFulfilled() bool {
	for _, item := range o.LineItems {
		if item.ItemStatus != StatusFulfilled {
			return false
		}
	}

	return true
}
