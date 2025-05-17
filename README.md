# Frappuccino ☕

Frappuccino is a production-ready RESTful API backend for managing a coffee shop system, written in Go and powered by PostgreSQL. It supports inventory management, menu operations, order processing, and a range of analytic reports. This project is an evolved version of the Hot-Coffee app and uses PostgreSQL instead of JSON for persistent, scalable storage.


## 🎯 Features

- Full support for **CRUD operations** on orders, menu items, and inventory.
- Relational schema with **ENUMs**, **ARRAYs**, and **JSONB** fields for flexibility and structure.
- Timestamp-based tracking of changes for orders, prices, and inventory.
- Advanced **reporting and analytics** including full-text search, popular items, and sales summaries.
- **Batch order processing** with transactional safety.
- Modular layered architecture with clean separation of concerns.
- Containerized with Docker and PostgreSQL.
- Built-in error handling and structured logging using `log/slog`.


## 🔧 How to Run

### 1. Use Docker Compose

```bash
docker compose up
```

This will:
- Start the PostgreSQL database using the configuration in `docker-compose.yml`.
- Automatically initialize the schema using `init.sql`.
- Run your compiled Go application from the `Dockerfile`.

### 2. Local Setup (Optional)

If you want to run the app manually:

```bash
export DATABASE_URL="postgres://latte:latte@localhost:5432/frappuccino?sslmode=disable"
go run cmd/main.go --port 8080
```


## 🧩 Technologies

- **Go 1.22+**
- **PostgreSQL 15+**
- **Docker + Docker Compose**
- **Standard Library only (except for `lib/pq`)**


## 📦 API Endpoints

### 🧾 Orders
- `POST /orders` — Create a new order
- `GET /orders` — Get all orders
- `GET /orders/{id}` — Get order by ID
- `PUT /orders/{id}` — Update order
- `DELETE /orders/{id}` — Delete order
- `POST /orders/{id}/close` — Close an order
- `POST /orders/batch-process` — Process multiple orders atomically

### 📋 Menu
- `POST /menu` — Create menu item
- `GET /menu` — Get all menu items
- `GET /menu/{id}` — Get menu item by ID
- `PUT /menu/{id}` — Update menu item
- `DELETE /menu/{id}` — Delete menu item

### 📦 Inventory
- `POST /inventory` — Add ingredient
- `GET /inventory` — Get all ingredients
- `GET /inventory/{id}` — Get ingredient by ID
- `PUT /inventory/{id}` — Update ingredient
- `DELETE /inventory/{id}` — Delete ingredient
- `GET /inventory/getLeftOvers` — Get paginated, sorted list of inventory leftovers

### 📊 Reports
- `GET /reports/total-sales` — Get total revenue
- `GET /reports/popular-items` — Get top-selling menu items
- `GET /orders/numberOfOrderedItems?startDate=&endDate=` — Get count of ordered items in date range
- `GET /reports/search?q=&filter=&minPrice=&maxPrice=` — Full-text search across menu, orders, and customers
- `GET /reports/orderedItemsByPeriod?period=day|month&month=&year=` — Get order trends by day or month


## 🗂️ Database Schema Highlights

### Core Tables
- `orders`: customer_name, status, total_amount, timestamps
- `order_items`: linked to orders + menu_items, quantity, price, customization (JSONB)
- `menu_items`: name, description, price, metadata (JSONB), category
- `menu_item_ingredients`: junction for ingredients + menu items
- `inventory`: ingredients stock with ENUM unit types
- `price_history`: tracks changes in item prices over time
- `inventory_transactions`: logs inventory movements by type
- `order_status_history`: logs all order status transitions


## 🐳 Docker Compose Setup

Ensure you have `init.sql`, `Dockerfile`, and `docker-compose.yml` in your project root:

```yaml
version: '3.8'

services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DB_HOST=db
      - DB_USER=latte
      - DB_PASSWORD=latte
      - DB_NAME=frappuccino
      - DB_PORT=5432
    depends_on:
      - db

  db:
    image: postgres:15
    environment:
      - POSTGRES_USER=latte
      - POSTGRES_PASSWORD=latte
      - POSTGRES_DB=frappuccino
    volumes:
      - ./init.sql:/docker-entrypoint-initdb.d/init.sql
```


## 🚀 Deployment Notes

- Exposed on `localhost:8080`
- PostgreSQL runs in a separate container as `db`
- To rebuild after changes:

```bash
docker compose down
docker compose build
docker compose up
```


## 📄 License

This project is licensed under the [MIT License](LICENSE).


## 👤 Authors

This project was created by:
- aykuanysh
- amibragim
