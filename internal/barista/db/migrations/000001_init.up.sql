CREATE SCHEMA IF NOT EXISTS barista;

CREATE TABLE barista.barista_orders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    item_type integer NOT NULL,
    item_name text NOT NULL,
    time_up timestamptz NOT NULL,
    created timestamptz NOT NULL DEFAULT now(),
    updated timestamptz
);
