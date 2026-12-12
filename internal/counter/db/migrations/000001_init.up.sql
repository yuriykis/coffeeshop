CREATE SCHEMA IF NOT EXISTS "order";

CREATE TABLE "order".orders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_source integer NOT NULL,
    loyalty_member_id uuid NOT NULL,
    order_status integer NOT NULL,
    created timestamptz NOT NULL DEFAULT now(),
    updated timestamptz
);

CREATE TABLE "order".line_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id uuid NOT NULL REFERENCES "order".orders (id) ON DELETE CASCADE,
    item_type integer NOT NULL,
    name text NOT NULL,
    price numeric(10, 2) NOT NULL,
    item_status integer NOT NULL,
    is_barista_order boolean NOT NULL,
    created timestamptz NOT NULL DEFAULT now(),
    updated timestamptz
);

CREATE INDEX idx_line_items_order_id ON "order".line_items (order_id);