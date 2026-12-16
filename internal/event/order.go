package event

import (
	"github.com/google/uuid"

	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
)

const (
	OrdersExchange           = "orders_topic"
	BaristaOrderedRoutingKey = "orders.barista"
	KitchenOrderedRoutingKey = "orders.kitchen"
	OrderUpRoutingKey        = "orders.up"
)

type BaristaOrdered struct {
	OrderID    uuid.UUID         `json:"order_id"`
	LineItemID uuid.UUID         `json:"line_item_id"`
	ItemType   commonv1.ItemType `json:"item_type"`
	Name       string            `json:"name"`
	Price      float64           `json:"price"`
}

type KitchenOrdered struct {
	OrderID    uuid.UUID         `json:"order_id"`
	LineItemID uuid.UUID         `json:"line_item_id"`
	ItemType   commonv1.ItemType `json:"item_type"`
	Name       string            `json:"name"`
	Price      float64           `json:"price"`
}

type OrderUp struct {
	OrderID    uuid.UUID         `json:"order_id"`
	LineItemID uuid.UUID         `json:"line_item_id"`
	ItemType   commonv1.ItemType `json:"item_type"`
	Name       string            `json:"name"`
}
