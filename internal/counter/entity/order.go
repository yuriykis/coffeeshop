// Package entity is the counter's domain layer: orders and the business rules
// that change them. It knows nothing about the database or transport.
package entity

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
)

// ErrOrderNotFound is returned when an order does not exist.
var ErrOrderNotFound = errors.New("order not found")

// LineItemNotFoundError is returned when a line item does not exist in an
// order.
type LineItemNotFoundError struct {
	OrderID    uuid.UUID
	LineItemID uuid.UUID
}

// Error implements the error interface.
func (e *LineItemNotFoundError) Error() string {
	return fmt.Sprintf(
		"line item %s not found in order %s",
		e.LineItemID,
		e.OrderID,
	)
}

type Order struct {
	ID              uuid.UUID
	OrderSource     commonv1.OrderSource
	LoyaltyMemberID uuid.UUID
	OrderStatus     commonv1.Status
	LineItems       []LineItem
}

type LineItem struct {
	ID             uuid.UUID
	ItemType       commonv1.ItemType
	Name           string
	Price          float64
	ItemStatus     commonv1.Status
	IsBaristaOrder bool
}

func NewOrder(
	orderSource commonv1.OrderSource,
	loyaltyMemberID uuid.UUID,
	orderStatus commonv1.Status,
) *Order {
	return &Order{
		ID:              uuid.New(),
		OrderSource:     orderSource,
		LoyaltyMemberID: loyaltyMemberID,
		OrderStatus:     orderStatus,
	}
}

func NewLineItem(
	itemType commonv1.ItemType,
	name string,
	price float64,
	itemStatus commonv1.Status,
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

// FulfillLineItem marks a line item as fulfilled. Once every line item is
// fulfilled, the whole order becomes fulfilled.
func (o *Order) FulfillLineItem(lineItemID uuid.UUID) error {
	item := o.lineItem(lineItemID)
	if item == nil {
		return &LineItemNotFoundError{OrderID: o.ID, LineItemID: lineItemID}
	}

	item.ItemStatus = commonv1.Status_STATUS_FULFILLED

	if o.allLineItemsFulfilled() {
		o.OrderStatus = commonv1.Status_STATUS_FULFILLED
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
		if item.ItemStatus != commonv1.Status_STATUS_FULFILLED {
			return false
		}
	}

	return true
}
