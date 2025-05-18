-- =============================
-- ENUM Types
-- =============================
CREATE TYPE order_status AS ENUM ('PENDING', 'CANCELED', 'CLOSED', 'OPEN');
CREATE TYPE unit_type AS ENUM ('G', 'ML', 'UNIT');
CREATE TYPE transaction_type AS ENUM ('INITIAL_STOCK', 'PURCHASE', 'RETURN', 'SALE', 'WASTE', 'ADJUSTMENT');


-- =============================
-- Tables
-- =============================

-- 1. orders - tracks main order information
CREATE TABLE orders (
    order_id SERIAL PRIMARY KEY,
    customer_name TEXT NOT NULL,
    status order_status NOT NULL DEFAULT 'PENDING',
    total_amount DECIMAL(10,2) NOT NULL CHECK(total_amount >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 2. menu_items - tracks available products for sale
CREATE TABLE menu_items (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL,
    category TEXT,
    tags TEXT[] NOT NULL DEFAULT '{}',
    allergens TEXT[] NOT NULL DEFAULT '{}',
    price DECIMAL(10,2) NOT NULL CHECK(price >= 0),
    metadata JSONB,
    search_vector tsvector GENERATED ALWAYS AS (
        to_tsvector('english', coalesce(name, '') || ' ' || coalesce(description, ''))
    ) STORED,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 3. inventory - tracks all available ingredients
CREATE TABLE inventory (
    inventory_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    quantity INTEGER NOT NULL CHECK(quantity >= 0),
    unit unit_type NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 4. order_items - tracks individual items in each order
CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders(order_id) ON DELETE CASCADE,
    menu_item_id INTEGER REFERENCES menu_items(id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL CHECK(quantity > 0),
    price_at_order DECIMAL(10,2) NOT NULL CHECK(price_at_order >= 0),
    customization JSONB
);

-- 5. menu_item_ingredients - junction table between menu items and ingredients
CREATE TABLE menu_item_ingredients (
    menu_item_id INTEGER REFERENCES menu_items(id) ON DELETE CASCADE,
    inventory_id INTEGER REFERENCES inventory(inventory_id) ON DELETE CASCADE,
    ingredient_amount INTEGER NOT NULL CHECK(ingredient_amount > 0),
    PRIMARY KEY (inventory_id, menu_item_id)
);

-- 6. order_status_history - tracks order state changes
CREATE TABLE order_status_history (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders(order_id) ON DELETE CASCADE,
    status order_status NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 7. price_history - tracks menu item price changes
CREATE TABLE price_history (
    id SERIAL PRIMARY KEY,
    menu_item_id INTEGER REFERENCES menu_items(id) ON DELETE CASCADE,
    old_price DECIMAL(10,2) NOT NULL CHECK(old_price >= 0),
    new_price DECIMAL(10,2) NOT NULL CHECK(new_price >= 0),
    changed_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 8. inventory_transactions - tracks all inventory changes
CREATE TABLE inventory_transactions (
    id SERIAL PRIMARY KEY,
    inventory_id INTEGER REFERENCES inventory(inventory_id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL CHECK(quantity >= 0),
    transaction_type transaction_type NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);


-- =============================
-- Indexes
-- =============================

-- 1. orders
-- For filtering/searching by order status
CREATE INDEX idx_orders_status ON orders(status);

-- For filtering/searching by customer name
CREATE INDEX idx_orders_customer_name ON orders(customer_name);

-- For analytics or filtered sorting (composite index)
CREATE INDEX idx_orders_status_created_at ON orders(status, created_at);



-- 2. menu_items

-- For full-text metadata queries (e.g., season, origin, dietary labels)
CREATE INDEX idx_menu_items_metadata ON menu_items USING GIN (metadata jsonb_path_ops);

-- For name lookup (you already have UNIQUE, but explicit index helps)
CREATE INDEX idx_menu_items_name ON menu_items(name);

-- Optional: full-text search vector (add column if needed)
CREATE INDEX idx_menu_items_search_vector ON menu_items USING GIN (search_vector);



-- 3. inventory

-- For filtering/grouping by unit type (ENUM)
CREATE INDEX idx_inventory_unit ON inventory(unit);

-- For fast lookup by ingredient name
CREATE INDEX idx_inventory_name ON inventory(name);



-- 4. order_items

-- For JOINs (parent relation)
CREATE INDEX idx_order_items_order_id ON order_items(order_id);

-- For JOINs (menu item relation)
CREATE INDEX idx_order_items_menu_item_id ON order_items(menu_item_id);

-- For filtering both order_id and menu_item_id at once (composite index)
CREATE INDEX idx_order_items_orderid_menuid ON order_items(order_id, menu_item_id);

-- For querying/filtering customization fields
CREATE INDEX idx_order_items_customization ON order_items USING GIN (customization jsonb_path_ops);



-- 5. menu_item_ingredients

-- For joining: from menu item to ingredients
CREATE INDEX idx_menu_item_ingredients_menu_id ON menu_item_ingredients(menu_item_id);

-- For joining: from ingredient to menu items
CREATE INDEX idx_menu_item_ingredients_inventory_id ON menu_item_ingredients(inventory_id);

-- For filtering both menu_item_id and inventory_id at once (composite index)
CREATE INDEX idx_menu_item_ingredients_order ON menu_item_ingredients (menu_item_id ASC, inventory_id ASC);

-- 6. order_status_history

-- For retrieving history per order
CREATE INDEX idx_order_status_history_order_id ON order_status_history(order_id);

-- For filtering by status (e.g., find all CLOSED transitions)
CREATE INDEX idx_order_status_history_status ON order_status_history(status);



-- 7. price_history

-- For filtering price changes by menu item
CREATE INDEX idx_price_history_menu_item_id ON price_history(menu_item_id);

-- For filtering by change date (e.g., get recent price changes)
CREATE INDEX idx_price_history_changed_at ON price_history(changed_at);



-- 8. inventory_transactions

-- For joining: ingredient usage per inventory item
CREATE INDEX idx_inventory_transactions_inventory_id ON inventory_transactions(inventory_id);

-- For filtering by transaction type (e.g., SALE, ADJUSTMENT)
CREATE INDEX idx_inventory_transactions_type ON inventory_transactions(transaction_type);


