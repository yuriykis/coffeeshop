package entity

import "fmt"

// The numeric values of the types below are stored in the database, so an
// existing value must never change its meaning.

// OrderSource says where an order was placed.
type OrderSource int32

const (
	OrderSourceUnspecified OrderSource = 0
	OrderSourceCounter     OrderSource = 1
	OrderSourceWeb         OrderSource = 2
)

// Status is the progress of an order or of a single line item.
type Status int32

const (
	StatusUnspecified Status = 0
	StatusPlaced      Status = 1
	StatusInProgress  Status = 2
	StatusFulfilled   Status = 3
)

// ItemType is a kind of drink or food a customer can order.
type ItemType int32

const (
	ItemTypeUnspecified        ItemType = 0
	ItemTypeCappuccino         ItemType = 1
	ItemTypeCoffeeBlack        ItemType = 2
	ItemTypeCoffeeWithRoom     ItemType = 3
	ItemTypeEspresso           ItemType = 4
	ItemTypeEspressoDouble     ItemType = 5
	ItemTypeLatte              ItemType = 6
	ItemTypeCakepop            ItemType = 7
	ItemTypeCroissant          ItemType = 8
	ItemTypeMuffin             ItemType = 9
	ItemTypeCroissantChocolate ItemType = 10
)

// String returns a readable name of the item type.
func (t ItemType) String() string {
	names := map[ItemType]string{
		ItemTypeUnspecified:        "UNSPECIFIED",
		ItemTypeCappuccino:         "CAPPUCCINO",
		ItemTypeCoffeeBlack:        "COFFEE_BLACK",
		ItemTypeCoffeeWithRoom:     "COFFEE_WITH_ROOM",
		ItemTypeEspresso:           "ESPRESSO",
		ItemTypeEspressoDouble:     "ESPRESSO_DOUBLE",
		ItemTypeLatte:              "LATTE",
		ItemTypeCakepop:            "CAKEPOP",
		ItemTypeCroissant:          "CROISSANT",
		ItemTypeMuffin:             "MUFFIN",
		ItemTypeCroissantChocolate: "CROISSANT_CHOCOLATE",
	}

	if name, ok := names[t]; ok {
		return name
	}

	return fmt.Sprintf("ItemType(%d)", int32(t))
}
