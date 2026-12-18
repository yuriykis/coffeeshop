CREATE SCHEMA IF NOT EXISTS kitchen;

CREATE TABLE kitchen.kitchen_orders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id uuid NOT NULL,
    item_type integer NOT NULL,
    item_name text NOT NULL,
    time_up timestamptz NOT NULL,
    created timestamptz NOT NULL DEFAULT now(),
    updated timestamptz
);
