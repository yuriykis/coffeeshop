// Package repo implements PostgreSQL persistence for the counter service.
package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yuriykis/coffeeshop/internal/counter/entity"
	commonv1 "github.com/yuriykis/coffeeshop/proto/common/v1"
)

const (
	insertOrderQuery = `
		INSERT INTO "order".orders (
			id, order_source, loyalty_member_id, order_status
		)
		VALUES ($1, $2, $3, $4)`

	insertLineItemQuery = `
		INSERT INTO "order".line_items (
			id, order_id, item_type, name, price, item_status, is_barista_order
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	selectOrdersQuery = `
		SELECT id, order_source, loyalty_member_id, order_status
		FROM "order".orders
		ORDER BY created ASC`

	selectLineItemsQuery = `
		SELECT id, order_id, item_type, name, price, item_status,
			is_barista_order
		FROM "order".line_items
		ORDER BY created ASC`

	lockOrderQuery = `
		SELECT 1
		FROM "order".orders
		WHERE id = $1
		FOR UPDATE`

	updateLineItemStatusQuery = `
		UPDATE "order".line_items
		SET item_status = $1, updated = now()
		WHERE id = $2 AND order_id = $3`

	fulfillOrderIfReadyQuery = `
		UPDATE "order".orders
		SET order_status = $1, updated = now()
		WHERE id = $2
			AND NOT EXISTS (
				SELECT 1
				FROM "order".line_items
				WHERE order_id = $2
					AND item_status <> $1
			)`
)

// LineItemNotFoundError is returned when a line item does not exist for an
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

// OrderRepo persists orders and their line items in PostgreSQL.
type OrderRepo struct {
	pool *pgxpool.Pool
}

// NewOrderRepo creates an OrderRepo backed by the given connection pool.
func NewOrderRepo(pool *pgxpool.Pool) *OrderRepo {
	return &OrderRepo{pool: pool}
}

// Create stores an order and all of its line items in a single transaction.
func (r *OrderRepo) Create(ctx context.Context, order *entity.Order) error {
	return r.withTx(ctx, func(tx pgx.Tx) error {
		if err := insertOrder(ctx, tx, order); err != nil {
			return err
		}

		return insertLineItems(ctx, tx, order.ID, order.LineItems)
	})
}

// GetAll returns all stored orders with their line items ordered by creation
// time.
func (r *OrderRepo) GetAll(ctx context.Context) ([]*entity.Order, error) {
	orders, byID, err := r.listOrders(ctx)
	if err != nil {
		return nil, err
	}

	if len(orders) == 0 {
		return orders, nil
	}

	err = r.attachLineItems(ctx, byID)
	if err != nil {
		return nil, err
	}

	return orders, nil
}

// FulfillLineItem marks a line item as fulfilled and marks its parent order as
// fulfilled once all of the order's line items are fulfilled.
func (r *OrderRepo) FulfillLineItem(
	ctx context.Context,
	orderID, lineItemID uuid.UUID,
) error {
	return r.withTx(ctx, func(tx pgx.Tx) error {
		return fulfillLineItemTx(ctx, tx, orderID, lineItemID)
	})
}

func (r *OrderRepo) withTx(
	ctx context.Context,
	fn func(pgx.Tx) error,
) (retErr error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		rbErr := tx.Rollback(ctx)
		if rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			retErr = errors.Join(
				retErr,
				fmt.Errorf("rollback transaction: %w", rbErr),
			)
		}
	}()

	err = fn(tx)
	if err != nil {
		return err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func fulfillLineItemTx(
	ctx context.Context,
	tx pgx.Tx,
	orderID, lineItemID uuid.UUID,
) error {
	fulfilled := int32(commonv1.Status_STATUS_FULFILLED)

	if _, err := tx.Exec(ctx, lockOrderQuery, orderID); err != nil {
		return fmt.Errorf("lock order %s: %w", orderID, err)
	}

	tag, err := tx.Exec(
		ctx,
		updateLineItemStatusQuery,
		fulfilled,
		lineItemID,
		orderID,
	)
	if err != nil {
		return fmt.Errorf("update line item %s: %w", lineItemID, err)
	}

	if tag.RowsAffected() == 0 {
		return &LineItemNotFoundError{
			OrderID:    orderID,
			LineItemID: lineItemID,
		}
	}

	_, err = tx.Exec(ctx, fulfillOrderIfReadyQuery, fulfilled, orderID)
	if err != nil {
		return fmt.Errorf("update order %s: %w", orderID, err)
	}

	return nil
}

func insertOrder(
	ctx context.Context,
	tx pgx.Tx,
	order *entity.Order,
) error {
	_, err := tx.Exec(
		ctx,
		insertOrderQuery,
		order.ID,
		int32(order.OrderSource),
		order.LoyaltyMemberID,
		int32(order.OrderStatus),
	)
	if err != nil {
		return fmt.Errorf("insert order %s: %w", order.ID, err)
	}

	return nil
}

func insertLineItems(
	ctx context.Context,
	tx pgx.Tx,
	orderID uuid.UUID,
	items []entity.LineItem,
) error {
	for _, item := range items {
		_, err := tx.Exec(
			ctx,
			insertLineItemQuery,
			item.ID,
			orderID,
			int32(item.ItemType),
			item.Name,
			item.Price,
			int32(item.ItemStatus),
			item.IsBaristaOrder,
		)
		if err != nil {
			return fmt.Errorf("insert line item %s: %w", item.ID, err)
		}
	}

	return nil
}

func (r *OrderRepo) listOrders(
	ctx context.Context,
) ([]*entity.Order, map[uuid.UUID]*entity.Order, error) {
	rows, err := r.pool.Query(ctx, selectOrdersQuery)
	if err != nil {
		return nil, nil, fmt.Errorf("query orders: %w", err)
	}
	defer rows.Close()

	var orders []*entity.Order

	byID := make(map[uuid.UUID]*entity.Order)

	for rows.Next() {
		var (
			order       entity.Order
			orderSource int32
			orderStatus int32
		)

		err = rows.Scan(
			&order.ID,
			&orderSource,
			&order.LoyaltyMemberID,
			&orderStatus,
		)
		if err != nil {
			return nil, nil, fmt.Errorf("scan order: %w", err)
		}

		order.OrderSource = commonv1.OrderSource(orderSource)
		order.OrderStatus = commonv1.Status(orderStatus)

		orders = append(orders, &order)
		byID[order.ID] = &order
	}

	err = rows.Err()
	if err != nil {
		return nil, nil, fmt.Errorf("iterate orders: %w", err)
	}

	return orders, byID, nil
}

func (r *OrderRepo) attachLineItems(
	ctx context.Context,
	byID map[uuid.UUID]*entity.Order,
) error {
	rows, err := r.pool.Query(ctx, selectLineItemsQuery)
	if err != nil {
		return fmt.Errorf("query line items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			item       entity.LineItem
			orderID    uuid.UUID
			itemType   int32
			itemStatus int32
		)

		err = rows.Scan(
			&item.ID,
			&orderID,
			&itemType,
			&item.Name,
			&item.Price,
			&itemStatus,
			&item.IsBaristaOrder,
		)
		if err != nil {
			return fmt.Errorf("scan line item: %w", err)
		}

		order, ok := byID[orderID]
		if !ok {
			continue
		}

		item.ItemType = commonv1.ItemType(itemType)
		item.ItemStatus = commonv1.Status(itemStatus)
		order.LineItems = append(order.LineItems, item)
	}

	err = rows.Err()
	if err != nil {
		return fmt.Errorf("iterate line items: %w", err)
	}

	return nil
}
