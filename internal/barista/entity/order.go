package entity

import (
	"time"

	"github.com/google/uuid"

	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
)

// BaristaOrder is a single drink the barista prepares.
type BaristaOrder struct {
	ID       uuid.UUID
	ItemType commonv1.ItemType
	ItemName string
	TimeUp   time.Time
}

// NewBaristaOrder creates a BaristaOrder for a drink that was ready at timeUp.
func NewBaristaOrder(
	itemType commonv1.ItemType,
	itemName string,
	timeUp time.Time,
) *BaristaOrder {
	return &BaristaOrder{
		ID:       uuid.New(),
		ItemType: itemType,
		ItemName: itemName,
		TimeUp:   timeUp,
	}
}
