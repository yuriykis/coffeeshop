package entity

import (
	"github.com/google/uuid"

	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
)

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
