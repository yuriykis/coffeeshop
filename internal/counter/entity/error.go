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

// ErrEmptyOrder is returned when an order is placed without any items.
var ErrEmptyOrder = errors.New("order has no items")

// UnknownProductError is returned when an ordered item type is not in the
// catalog.
type UnknownProductError struct {
	ItemType commonv1.ItemType
}

// Error implements the error interface.
func (e *UnknownProductError) Error() string {
	return fmt.Sprintf("unknown product: %s", e.ItemType)
}
