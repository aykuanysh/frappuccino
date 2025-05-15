
-- ENUM Types
CREATE TYPE order_status AS ENUM ('PENDING', 'CANCELED', 'CLOSED');
CREATE TYPE inventory_unit AS ENUM ('kg', 'g', 'ml', 'unit');
CREATE TYPE transaction_type AS ENUM ('initial_stock', 'purchase', 'waste', 'adjustment');

-- Tables
CREATE TABLE menu_items (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL,
    price DECIMAL(10,2) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE price_history (
    id SERIAL PRIMARY KEY,
    menu_item_id INTEGER REFERENCES menu_items(id),
    old_price DECIMAL(10,2) NOT NULL,
    new_price DECIMAL(10,2) NOT NULL,
    changed_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    customer_name TEXT NOT NULL,
    status order_status NOT NULL,
    total INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE menu_item_ingredients (
    inventory_id SERIAL,
    menu_item_id SERIAL,
    quantity INTEGER NOT NULL,
    PRIMARY KEY (inventory_id, menu_item_id)
);

CREATE TABLE order_items (
    order_id SERIAL,
    menu_item_id SERIAL,
    quantity INTEGER NOT NULL,
    PRIMARY KEY (order_id, menu_item_id)
);

CREATE TABLE inventory (
    inventory_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    quantity INTEGER NOT NULL,
    unit inventory_unit NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE inventory_transactions (
    id SERIAL PRIMARY KEY,
    inventory_id INTEGER REFERENCES inventory(inventory_id),
    quantity INTEGER NOT NULL,
    transaction_type transaction_type NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE order_status_history (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders(id),
    status order_status NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT now()
);