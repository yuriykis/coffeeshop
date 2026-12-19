-- name: CreateOrder :exec
INSERT INTO "order".orders (
    id,
    order_source,
    loyalty_member_id,
    order_status
) VALUES (
    $1, $2, $3, $4
);

-- name: CreateLineItem :exec
INSERT INTO "order".line_items (
    id,
    order_id,
    item_type,
    name,
    price,
    item_status,
    is_barista_order
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
);

-- name: ListOrders :many
SELECT *
FROM "order".orders
ORDER BY created ASC;

-- name: ListLineItems :many
SELECT *
FROM "order".line_items
ORDER BY created ASC;

-- name: GetOrderForUpdate :one
SELECT *
FROM "order".orders
WHERE id = $1
FOR UPDATE;

-- name: ListLineItemsByOrder :many
SELECT *
FROM "order".line_items
WHERE order_id = $1
ORDER BY created ASC;

-- name: UpdateOrderStatus :exec
UPDATE "order".orders
SET order_status = $1, updated = now()
WHERE id = $2;

-- name: UpdateLineItemStatus :exec
UPDATE "order".line_items
SET item_status = $1, updated = now()
WHERE id = $2;
