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
SELECT id, order_source, loyalty_member_id, order_status
FROM "order".orders
ORDER BY created ASC;

-- name: ListLineItems :many
SELECT id, order_id, item_type, name, price, item_status, is_barista_order
FROM "order".line_items
ORDER BY created ASC;

-- name: LockOrder :exec
SELECT 1
FROM "order".orders
WHERE id = $1
FOR UPDATE;

-- name: UpdateLineItemStatus :execrows
UPDATE "order".line_items
SET item_status = $1, updated = now()
WHERE id = $2 AND order_id = $3;

-- name: FulfillOrderIfReady :exec
UPDATE "order".orders
SET order_status = sqlc.arg(status), updated = now()
WHERE "order".orders.id = sqlc.arg(order_id)
    AND NOT EXISTS (
        SELECT 1
        FROM "order".line_items
        WHERE order_id = sqlc.arg(order_id)
            AND item_status <> sqlc.arg(status)
    );
