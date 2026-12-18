// Package repo implements PostgreSQL persistence for the kitchen service.
package repo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yuriykis/coffeeshop/internal/kitchen/db/sqlc"
	"github.com/yuriykis/coffeeshop/internal/kitchen/entity"
)

// OrderRepo persists kitchen orders in PostgreSQL using queries generated
// by sqlc. The sqlc types stay inside this package.
type OrderRepo struct {
	q *sqlc.Queries
}

// NewOrderRepo creates an OrderRepo backed by the given connection pool.
func NewOrderRepo(pool *pgxpool.Pool) *OrderRepo {
	return &OrderRepo{q: sqlc.New(pool)}
}

// Create stores a kitchen order.
func (r *OrderRepo) Create(
	ctx context.Context,
	order *entity.KitchenOrder,
) error {
	_, err := r.q.CreateOrder(ctx, sqlc.CreateOrderParams{
		ID:       order.ID,
		OrderID:  order.OrderID,
		ItemType: int32(order.ItemType),
		ItemName: order.ItemName,
		TimeUp:   pgtype.Timestamptz{Time: order.TimeUp, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("insert kitchen order %s: %w", order.ID, err)
	}

	return nil
}
