package entity

import (
	"time"

	"github.com/google/uuid"

	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
)

// KitchenOrder is a single dish the kitchen prepares.
type KitchenOrder struct {
	ID       uuid.UUID
	OrderID  uuid.UUID
	ItemType commonv1.ItemType
	ItemName string
	TimeUp   time.Time
}

// NewKitchenOrder creates a KitchenOrder for a dish that was ready at timeUp.
func NewKitchenOrder(
	orderID uuid.UUID,
	itemType commonv1.ItemType,
	itemName string,
	timeUp time.Time,
) *KitchenOrder {
	return &KitchenOrder{
		ID:       uuid.New(),
		OrderID:  orderID,
		ItemType: itemType,
		ItemName: itemName,
		TimeUp:   timeUp,
	}
}
