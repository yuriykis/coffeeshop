package entity

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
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
