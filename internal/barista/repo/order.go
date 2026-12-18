// Package repo implements PostgreSQL persistence for the barista service.
package repo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yuriykis/coffeeshop/internal/barista/db/sqlc"
	"github.com/yuriykis/coffeeshop/internal/barista/entity"
)

// OrderRepo persists barista orders in PostgreSQL using queries generated
// by sqlc. The sqlc types stay inside this package.
type OrderRepo struct {
	q *sqlc.Queries
}

// NewOrderRepo creates an OrderRepo backed by the given connection pool.
func NewOrderRepo(pool *pgxpool.Pool) *OrderRepo {
	return &OrderRepo{q: sqlc.New(pool)}
}

// Create stores a barista order.
func (r *OrderRepo) Create(
	ctx context.Context,
	order *entity.BaristaOrder,
) error {
	_, err := r.q.CreateOrder(ctx, sqlc.CreateOrderParams{
		ID:       order.ID,
		ItemType: int32(order.ItemType),
		ItemName: order.ItemName,
		TimeUp:   pgtype.Timestamptz{Time: order.TimeUp, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("insert barista order %s: %w", order.ID, err)
	}

	return nil
}
