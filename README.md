# Frappuccino ☕

Frappuccino is a RESTful API backend for managing a coffee shop system using Go and PostgreSQL. It supports inventory, menu, orders, and reporting.

## 🔧 How to Run

### 1. Set up PostgreSQL

You can use Docker to start a PostgreSQL instance:

```bash
docker-compose up -d
```

### 2. Set Environment Variable

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/frappuccino?sslmode=disable"
```

### 3. Run the server

```bash
go run cmd/main.go --port 8080
```

---

## 📦 API Endpoints

### 🧾 Orders
- `POST /orders` — Create a new order
- `GET /orders` — Get all orders
- `GET /orders/{id}` — Get order by ID
- `PUT /orders/{id}` — Update order
- `DELETE /orders/{id}` — Delete order
- `POST /orders/{id}/close` — Close order

### 📋 Menu
- `POST /menu` — Create menu item
- `GET /menu` — Get all menu items
- `GET /menu/{id}` — Get menu item by ID
- `PUT /menu/{id}` — Update menu item
- `DELETE /menu/{id}` — Delete menu item

### 📦 Inventory
- `POST /inventory` — Add new ingredient
- `GET /inventory` — List inventory
- `GET /inventory/{id}` — Get ingredient by ID
- `PUT /inventory/{id}` — Update ingredient
- `DELETE /inventory/{id}` — Remove ingredient

### 📊 Reports
- `GET /reports/total-sales` — Total revenue
- `GET /reports/popular-items` — Popular menu items

---

## 🐳 Docker Compose

Create a `docker-compose.yml`:

```yaml
version: "3.9"

services:
  db:
    image: postgres:15
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: frappuccino
    ports:
      - "5432:5432"
    volumes:
      - db_data:/var/lib/postgresql/data

volumes:
  db_data:
```

---

## ✅ License

MIT