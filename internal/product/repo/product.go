// Package repo provides access to the product catalog.
package repo

import (
	"context"

	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
	productv1 "github.com/yuriykis/coffeeshop/proto/product/v1"
)

// ProductRepo serves a product catalog kept in memory.
type ProductRepo struct {
	items  []*productv1.Item
	byType map[commonv1.ItemType]*productv1.Item
}

// NewProductRepo creates a ProductRepo with a hardcoded catalog.
func NewProductRepo() *ProductRepo {
	items := []*productv1.Item{
		{
			Type:  commonv1.ItemType_ITEM_TYPE_CAPPUCCINO,
			Name:  "CAPPUCCINO",
			Price: 4.5,
		},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_COFFEE_BLACK,
			Name:  "COFFEE_BLACK",
			Price: 3,
		},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_COFFEE_WITH_ROOM,
			Name:  "COFFEE_WITH_ROOM",
			Price: 3,
		},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_ESPRESSO,
			Name:  "ESPRESSO",
			Price: 3.5,
		},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_ESPRESSO_DOUBLE,
			Name:  "ESPRESSO_DOUBLE",
			Price: 4.5,
		},
		{Type: commonv1.ItemType_ITEM_TYPE_LATTE, Name: "LATTE", Price: 4.5},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_CAKEPOP,
			Name:  "CAKEPOP",
			Price: 2.5,
		},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_CROISSANT,
			Name:  "CROISSANT",
			Price: 3.25,
		},
		{Type: commonv1.ItemType_ITEM_TYPE_MUFFIN, Name: "MUFFIN", Price: 3},
		{
			Type:  commonv1.ItemType_ITEM_TYPE_CROISSANT_CHOCOLATE,
			Name:  "CROISSANT_CHOCOLATE",
			Price: 3.5,
		},
	}

	byType := make(map[commonv1.ItemType]*productv1.Item, len(items))
	for _, item := range items {
		byType[item.GetType()] = item
	}

	return &ProductRepo{
		items:  items,
		byType: byType,
	}
}

// GetAll returns every product in the catalog.
func (r *ProductRepo) GetAll(_ context.Context) ([]*productv1.Item, error) {
	return r.items, nil
}

// GetByTypes returns the products of the given types, skipping unknown types.
func (r *ProductRepo) GetByTypes(
	_ context.Context,
	itemTypes []commonv1.ItemType,
) ([]*productv1.Item, error) {
	items := make([]*productv1.Item, 0, len(itemTypes))
	for _, itemType := range itemTypes {
		item, ok := r.byType[itemType]
		if !ok {
			continue
		}

		items = append(items, item)
	}

	return items, nil
}
