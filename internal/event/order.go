package event

const (
	OrdersExchange   = "orders_topic"
	OrdersRoutingKey = "orders.placed"
)

type OrderPlaced struct {
	LoyaltyMemberID string `json:"loyalty_member_id"`
	BaristaItems    int    `json:"barista_items"`
	KitchenItems    int    `json:"kitchen_items"`
}
