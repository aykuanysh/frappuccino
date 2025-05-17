-- ENUM Types
CREATE TYPE order_status AS ENUM ('PENDING', 'CANCELED', 'CLOSED', 'OPEN');
CREATE TYPE unit_type AS ENUM ('G', 'KG', 'ML', 'L', 'UNIT', 'PACK', 'BOTTLE', 'CAN');
CREATE TYPE transaction_type AS ENUM ('INITIAL_STOCK', 'PURCHASE', 'RETURN', 'SALE', 'WASTE', 'ADJUSTMENT');


-- Tables
CREATE TABLE orders (
    order_id SERIAL PRIMARY KEY,
    customer_name TEXT NOT NULL,
    status order_status NOT NULL DEFAULT 'PENDING',
    total_amount DECIMAL(10,2) NOT NULL CHECK(total_amount >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE menu_items (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL,
    category TEXT,
    tags TEXT[] DEFAULT '{}',
    allergens TEXT[] DEFAULT '{}',
    price DECIMAL(10,2) NOT NULL CHECK(price >= 0),
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE inventory (
    inventory_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    quantity INTEGER NOT NULL CHECK(quantity >= 0),
    unit unit_type NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders(order_id) ON DELETE CASCADE,
    menu_item_id INTEGER REFERENCES menu_items(id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL CHECK(quantity > 0),
    price_at_order DECIMAL(10,2) NOT NULL,
    customization JSONB
);

CREATE TABLE menu_item_ingredients (
    inventory_id INTEGER REFERENCES inventory(inventory_id) ON DELETE CASCADE,
    menu_item_id INTEGER REFERENCES menu_items(id) ON DELETE CASCADE,
    ingredient_amount INTEGER NOT NULL CHECK(ingredient_amount > 0),
    PRIMARY KEY (inventory_id, menu_item_id)
);

CREATE TABLE order_status_history (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders(order_id) ON DELETE CASCADE,
    status order_status NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE price_history (
    id SERIAL PRIMARY KEY,
    menu_item_id INTEGER REFERENCES menu_items(id) ON DELETE CASCADE,
    old_price DECIMAL(10,2) NOT NULL CHECK(old_price >= 0),
    new_price DECIMAL(10,2) NOT NULL CHECK(new_price >= 0),
    changed_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE inventory_transactions (
    id SERIAL PRIMARY KEY,
    inventory_id INTEGER REFERENCES inventory(inventory_id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL CHECK(quantity >= 0),
    transaction_type transaction_type NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);


-- Indexes

-- Speeds up filtering by status, customer or JSON keys
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_customer_name ON orders(customer_name);
CREATE INDEX idx_order_items_customization ON order_items USING GIN (customization jsonb_path_ops);
CREATE INDEX idx_menu_items_metadata ON menu_items USING GIN (metadata jsonb_path_ops);

-- For fast joins
CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_menu_item_id ON order_items(menu_item_id);
CREATE INDEX idx_menu_item_ingredients_menu_id ON menu_item_ingredients(menu_item_id);
CREATE INDEX idx_menu_item_ingredients_inventory_id ON menu_item_ingredients(inventory_id);

-- For analytics
CREATE INDEX idx_order_status_history_order_id ON order_status_history(order_id);
CREATE INDEX idx_inventory_transactions_inventory_id ON inventory_transactions(inventory_id);
