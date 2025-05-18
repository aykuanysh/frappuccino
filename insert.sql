BEGIN TRANSACTION;

INSERT INTO inventory (inventory_id, name, quantity, unit, created_at, updated_at) VALUES
(1, 'Espresso Beans', 24000, 'G', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(2, 'Milk', 41000, 'ML', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(3, 'Almond Milk', 33000, 'ML', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(4, 'Oat Milk', 17000, 'ML', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(5, 'Sugar', 8000, 'G', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(6, 'Vanilla Syrup', 10000, 'ML', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(7, 'Caramel Syrup', 9000, 'ML', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(8, 'Whipped Cream', 1800, 'G', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(9, 'Chocolate Syrup', 3100, 'ML', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(10, 'Cocoa Powder', 4000, 'G', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(11, 'Flour', 13000, 'G', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(12, 'Eggs', 88, 'UNIT', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(13, 'Butter', 8000, 'G', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(14, 'Blueberries', 2200, 'G', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(15, 'Strawberries', 2100, 'G', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(16, 'Banana', 32, 'UNIT', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(17, 'Matcha Powder', 3540, 'G', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(18, 'Cinnamon', 860, 'G', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(19, 'Ice Cubes', 14000, 'G', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(20, 'Lemon', 52, 'UNIT', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(21, 'Small Paper Cups', 145, 'UNIT', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(22, 'Medium Paper Cups', 124, 'UNIT', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(23, 'Large Paper Cups', 161, 'UNIT', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(24, 'Plastic Lids', 400, 'UNIT', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(25, 'Drink Sleeves', 240, 'UNIT', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);


INSERT INTO menu_items (id, name, description, category, tags, allergens, price, metadata, created_at, updated_at) VALUES
(1, 'Espresso', 'A fresh and delicious espresso perfect for any time of day.', 'Drink', ARRAY['strong', 'classic']::TEXT[], ARRAY[]::TEXT[], 750, '{"season": "spring", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(2, 'Latte', 'A fresh and delicious latte perfect for any time of day.', 'Drink', ARRAY['milky', 'hot']::TEXT[], ARRAY['milk']::TEXT[], 1200, '{"season": "spring", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(3, 'Cappuccino', 'A fresh and delicious cappuccino perfect for any time of day.', 'Drink', ARRAY['frothy', 'classic']::TEXT[], ARRAY['milk']::TEXT[], 1200, '{"season": "winter", "popular": false}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(4, 'Americano', 'A fresh and delicious americano perfect for any time of day.', 'Drink', ARRAY['smooth', 'bold']::TEXT[], ARRAY[]::TEXT[], 900, '{"season": "autumn", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(5, 'Mocha', 'A fresh and delicious mocha perfect for any time of day.', 'Drink', ARRAY['chocolate', 'sweet']::TEXT[], ARRAY['milk']::TEXT[], 1150, '{"season": "spring", "popular": false}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(6, 'Matcha Latte', 'A fresh and delicious matcha latte perfect for any time of day.', 'Drink', ARRAY['green', 'trendy']::TEXT[], ARRAY['milk']::TEXT[], 1300, '{"season": "spring", "popular": false}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(7, 'Chai Latte', 'A fresh and delicious chai latte perfect for any time of day.', 'Drink', ARRAY['spicy', 'warm']::TEXT[], ARRAY['milk']::TEXT[], 1200, '{"season": "spring", "popular": false}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(8, 'Iced Coffee', 'A fresh and delicious iced coffee perfect for any time of day.', 'Drink', ARRAY['cold', 'refreshing']::TEXT[], ARRAY[]::TEXT[], 1200, '{"season": "winter", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(9, 'Hot Chocolate', 'A fresh and delicious hot chocolate perfect for any time of day.', 'Drink', ARRAY['chocolate', 'sweet']::TEXT[], ARRAY['milk']::TEXT[], 1000, '{"season": "autumn", "popular": false}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(10, 'Blueberry Muffin', 'A fresh and delicious blueberry muffin perfect for any time of day.', 'Food', ARRAY['baked', 'fruit']::TEXT[], ARRAY['eggs', 'flour']::TEXT[], 750, '{"season": "winter", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(11, 'Croissant', 'A fresh and delicious croissant perfect for any time of day.', 'Food', ARRAY['buttery', 'flaky']::TEXT[], ARRAY['butter', 'flour']::TEXT[], 900, '{"season": "autumn", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(12, 'Banana Bread', 'A fresh and delicious banana bread perfect for any time of day.', 'Food', ARRAY['sweet', 'moist']::TEXT[], ARRAY['eggs', 'banana']::TEXT[], 850, '{"season": "autumn", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(13, 'Cheesecake', 'A fresh and delicious cheesecake perfect for any time of day.', 'Dessert', ARRAY['creamy', 'rich']::TEXT[], ARRAY['milk', 'eggs']::TEXT[], 1150, '{"season": "autumn", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(14, 'Lemon Tart', 'A fresh and delicious lemon tart perfect for any time of day.', 'Dessert', ARRAY['zesty', 'tangy']::TEXT[], ARRAY['eggs', 'flour']::TEXT[], 1050, '{"season": "winter", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(15, 'Chocolate Cake', 'A fresh and delicious chocolate cake perfect for any time of day.', 'Dessert', ARRAY['rich', 'chocolate']::TEXT[], ARRAY['eggs', 'flour', 'milk']::TEXT[], 900, '{"season": "autumn", "popular": false}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(16, 'Frappuccino', 'A fresh and delicious frappuccino perfect for any time of day.', 'Drink', ARRAY['blended', 'cold']::TEXT[], ARRAY['milk']::TEXT[], 1450, '{"season": "winter", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(17, 'Raf Coffee', 'A fresh and delicious raf coffee perfect for any time of day.', 'Drink', ARRAY['creamy', 'sweet']::TEXT[], ARRAY['milk']::TEXT[], 1200, '{"season": "autumn", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(18, 'Vanilla Cold Brew', 'A fresh and delicious vanilla cold brew perfect for any time of day.', 'Drink', ARRAY['cold', 'vanilla']::TEXT[], ARRAY['milk']::TEXT[], 1350, '{"season": "autumn", "popular": false}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(19, 'Honey Citrus Mint Tea', 'A fresh and delicious honey citrus mint tea perfect for any time of day.', 'Drink', ARRAY['tea', 'citrus']::TEXT[], ARRAY[]::TEXT[], 1050, '{"season": "winter", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
(20, 'Caramel Macchiato', 'A fresh and delicious caramel macchiato perfect for any time of day.', 'Drink', ARRAY['layered', 'caramel']::TEXT[], ARRAY['milk']::TEXT[], 1450, '{"season": "summer", "popular": true}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);


INSERT INTO menu_item_ingredients (menu_item_id, inventory_id, ingredient_amount) VALUES
(1, 1, 30),
(2, 1, 30),
(2, 2, 150),
(3, 1, 40),
(3, 2, 100),
(4, 1, 60),
(5, 1, 30),
(5, 2, 100),
(5, 9, 20),
(6, 2, 150),
(6, 17, 30),
(7, 2, 150),
(7, 18, 10),
(8, 1, 10),
(8, 19, 100),
(9, 2, 150),
(9, 9, 40),
(10, 11, 100),
(10, 12, 2),
(10, 14, 50),
(11, 11, 100),
(11, 13, 100),
(12, 11, 100),
(12, 12, 3),
(12, 16, 2),
(13, 2, 250),
(13, 12, 3),
(14, 11, 200),
(14, 12, 3),
(14, 20, 2),
(15, 2, 100),
(15, 10, 30),
(15, 11, 100),
(15, 12, 2),
(16, 1, 30),
(16, 2, 150),
(16, 8, 20),
(16, 19, 100),
(17, 1, 30),
(17, 2, 100),
(17, 5, 5),
(18, 1, 30),
(18, 2, 100),
(18, 6, 10),
(19, 20, 1),
(20, 1, 30),
(20, 2, 100),
(20, 7, 10);


INSERT INTO orders (order_id, customer_name, status, total_amount, created_at, updated_at) VALUES
(1, 'Yermek', 'PENDING', 1450, '2023-09-01T18:05:00', '2023-09-01T18:05:00'),
(2, 'Kamila', 'CANCELED', 7100, '2023-07-05T21:30:00', '2023-07-05T21:30:00'),
(3, 'Dina', 'CANCELED', 3800, '2024-04-30T09:25:00', '2024-04-30T09:25:00'),
(4, 'Yermek', 'PENDING', 6600, '2023-10-21T00:37:00', '2023-10-21T00:37:00'),
(5, 'Zhansaya', 'PENDING', 900, '2023-08-26T02:57:00', '2023-08-26T02:57:00'),
(6, 'Dana', 'CANCELED', 1350, '2023-09-20T21:31:00', '2023-09-20T21:31:00'),
(7, 'Bauyrzhan', 'OPEN', 3900, '2023-09-02T15:51:00', '2023-09-02T15:51:00'),
(8, 'Aigerim', 'CLOSED', 8000, '2023-12-03T13:29:00', '2023-12-03T13:29:00'),
(9, 'Kamila', 'PENDING', 5300, '2023-09-05T06:12:00', '2023-09-05T06:12:00'),
(10, 'Yermek', 'PENDING', 1350, '2023-12-13T17:06:00', '2023-12-13T17:06:00'),
(11, 'Dias', 'CANCELED', 2350, '2023-07-25T13:31:00', '2023-07-25T13:31:00'),
(12, 'Aigerim', 'PENDING', 5400, '2023-11-16T08:59:00', '2023-11-16T08:59:00'),
(13, 'Kamila', 'OPEN', 3600, '2023-07-19T06:18:00', '2023-07-19T06:18:00'),
(14, 'Bauyrzhan', 'PENDING', 5800, '2023-10-08T01:03:00', '2023-10-08T01:03:00'),
(15, 'Dias', 'CANCELED', 7450, '2023-06-05T19:04:00', '2023-06-05T19:04:00'),
(16, 'Yerassyl', 'PENDING', 6200, '2024-03-13T02:26:00', '2024-03-13T02:26:00'),
(17, 'Zhansaya', 'CLOSED', 1500, '2023-08-31T08:25:00', '2023-08-31T08:25:00'),
(18, 'Zhandos', 'PENDING', 7200, '2023-05-05T14:39:00', '2023-05-05T14:39:00'),
(19, 'Alina', 'CLOSED', 6600, '2023-06-05T07:23:00', '2023-06-05T07:23:00'),
(20, 'Madina', 'PENDING', 5050, '2024-04-06T17:19:00', '2024-04-06T17:19:00'),
(21, 'Dana', 'CANCELED', 900, '2023-09-17T09:38:00', '2023-09-17T09:38:00'),
(22, 'Zhansaya', 'CLOSED', 3600, '2024-01-14T15:16:00', '2024-01-14T15:16:00'),
(23, 'Aigerim', 'CLOSED', 1000, '2023-05-23T00:21:00', '2023-05-23T00:21:00'),
(24, 'Bauyrzhan', 'OPEN', 6750, '2024-02-07T22:27:00', '2024-02-07T22:27:00'),
(25, 'Aruzhan', 'CLOSED', 4700, '2024-02-23T17:09:00', '2024-02-23T17:09:00'),
(26, 'Dina', 'PENDING', 1800, '2023-10-31T06:43:00', '2023-10-31T06:43:00'),
(27, 'Kamila', 'OPEN', 1300, '2024-03-13T23:09:00', '2024-03-13T23:09:00'),
(28, 'Dina', 'OPEN', 3300, '2023-05-13T05:47:00', '2023-05-13T05:47:00'),
(29, 'Kamila', 'PENDING', 4800, '2023-11-12T01:54:00', '2023-11-12T01:54:00'),
(30, 'Madina', 'CANCELED', 2300, '2023-08-23T00:42:00', '2023-08-23T00:42:00');

INSERT INTO order_items (order_id, menu_item_id, quantity, price_at_order) VALUES
(1, 16, 1, 1450),
(2, 6, 3, 1300),
(2, 9, 2, 1000),
(2, 17, 1, 1200),
(3, 12, 2, 850),
(3, 15, 1, 900),
(3, 17, 1, 1200),
(4, 8, 1, 1200),
(4, 19, 1, 1050),
(4, 20, 3, 1450),
(5, 11, 1, 900),
(6, 18, 1, 1350),
(7, 7, 1, 1200),
(7, 4, 3, 900),
(8, 2, 2, 1200),
(8, 4, 3, 900),
(8, 20, 2, 1450),
(9, 15, 1, 900),
(9, 5, 2, 1150),
(9, 14, 2, 1050),
(10, 18, 1, 1350),
(11, 7, 1, 1200),
(11, 13, 1, 1150),
(12, 10, 3, 750),
(12, 14, 3, 1050),
(13, 2, 3, 1200),
(14, 16, 1, 1450),
(14, 17, 1, 1200),
(14, 19, 3, 1050),
(15, 8, 3, 1200),
(15, 13, 1, 1150),
(15, 4, 3, 900),
(16, 19, 2, 1050),
(16, 20, 2, 1450),
(16, 17, 1, 1200),
(17, 10, 2, 750),
(18, 4, 1, 900),
(18, 3, 3, 1200),
(18, 18, 2, 1350),
(19, 6, 3, 1300),
(19, 15, 3, 900),
(20, 4, 1, 900),
(20, 5, 1, 1150),
(20, 9, 3, 1000),
(21, 11, 1, 900),
(22, 3, 3, 1200),
(23, 9, 1, 1000),
(24, 1, 3, 750),
(24, 4, 1, 900),
(24, 3, 3, 1200),
(25, 5, 2, 1150),
(25, 2, 2, 1200),
(26, 4, 2, 900),
(27, 6, 1, 1300),
(28, 14, 2, 1050),
(28, 8, 1, 1200),
(29, 8, 2, 1200),
(29, 7, 2, 1200),
(30, 13, 2, 1150);


INSERT INTO order_status_history VALUES
(1, 1, 'CLOSED', '2025-05-17T07:01:34.009968'),
(2, 2, 'CLOSED', '2025-05-17T07:01:34.009968'),
(3, 3, 'PENDING', '2025-05-17T07:01:34.009968'),
(4, 4, 'PENDING', '2025-05-17T07:01:34.009968'),
(5, 5, 'CANCELED', '2025-05-17T07:01:34.009968'),
(6, 6, 'PENDING', '2025-05-17T07:01:34.009968'),
(7, 7, 'CLOSED', '2025-05-17T07:01:34.009968'),
(8, 8, 'CANCELED', '2025-05-17T07:01:34.009968'),
(9, 9, 'PENDING', '2025-05-17T07:01:34.009968'),
(10, 10, 'CANCELED', '2025-05-17T07:01:34.009968');

INSERT INTO inventory_transactions VALUES
(1, 2, 408, 'INITIAL_STOCK', '2025-05-17T07:01:34.009968'),
(2, 3, 175, 'ADJUSTMENT', '2025-05-17T07:01:34.009968'),
(3, 4, 590, 'PURCHASE', '2025-05-17T07:01:34.009968'),
(4, 5, 381, 'ADJUSTMENT', '2025-05-17T07:01:34.009968'),
(5, 6, 387, 'SALE', '2025-05-17T07:01:34.009968'),
(6, 7, 854, 'RETURN', '2025-05-17T07:01:34.009968'),
(7, 8, 476, 'PURCHASE', '2025-05-17T07:01:34.009968'),
(8, 9, 859, 'ADJUSTMENT', '2025-05-17T07:01:34.009968'),
(9, 10, 920, 'RETURN', '2025-05-17T07:01:34.009968'),
(10, 1, 731, 'SALE', '2025-05-17T07:01:34.009968');

INSERT INTO price_history VALUES
(1, 1, 4.46, 7.97, '2025-05-17T07:01:34.009968'),
(2, 2, 4.64, 5.31, '2025-05-17T07:01:34.009968'),
(3, 3, 2.68, 7.62, '2025-05-17T07:01:34.009968'),
(4, 4, 4.49, 5.69, '2025-05-17T07:01:34.009968'),
(5, 5, 2.19, 6.89, '2025-05-17T07:01:34.009968'),
(6, 6, 3.62, 5.36, '2025-05-17T07:01:34.009968'),
(7, 7, 2.22, 6.98, '2025-05-17T07:01:34.009968'),
(8, 8, 4.35, 5.42, '2025-05-17T07:01:34.009968'),
(9, 9, 2.66, 6.7, '2025-05-17T07:01:34.009968'),
(10, 10, 3.66, 7.85, '2025-05-17T07:01:34.009968');

-- Заказы
SELECT setval('orders_order_id_seq', (SELECT MAX(order_id) FROM orders));

-- Позиции заказов
SELECT setval('order_items_id_seq', (SELECT MAX(id) FROM order_items));

-- Меню
SELECT setval('menu_items_id_seq', (SELECT MAX(id) FROM menu_items));

-- Инвентарь
SELECT setval('inventory_inventory_id_seq', (SELECT MAX(inventory_id) FROM inventory));

-- История статусов заказов
SELECT setval('order_status_history_id_seq', (SELECT MAX(id) FROM order_status_history));

-- История цен
SELECT setval('price_history_id_seq', (SELECT MAX(id) FROM price_history));

-- Транзакции инвентаря
SELECT setval('inventory_transactions_id_seq', (SELECT MAX(id) FROM inventory_transactions));


COMMIT;