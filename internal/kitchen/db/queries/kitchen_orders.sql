-- name: CreateOrder :one
INSERT INTO kitchen.kitchen_orders (
    id,
    order_id,
    item_type,
    item_name,
    time_up
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING *;
