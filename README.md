# Go E-Commerce Backend & Storefront

A production-grade e-commerce REST API and integrated storefront built in **Go** using **Clean / Hexagonal Architecture**, **MySQL (GORM)**, **JWT Authentication**, and **Role-Based Access Control (RBAC)**.

## Architecture & Features
- **Clean Architecture Layers:** `Model` → `Repository` → `Service` → `Controller` with interface-driven dependency injection.
- **Authentication & RBAC:** `bcrypt` password hashing, stateless JWT tokens (`HS256`), and `AuthMiddleware` / `AdminOnly` route guards.
- **ACID Transactional Checkout:** Pessimistic row-level locking (`SELECT ... FOR UPDATE`) to prevent overselling under concurrent requests, plus automatic quantity aggregation into active confirmed orders.
- **Interactive Storefront UI:** Single-page dashboard (`web/index.html`) with live product search, role badges, and formatted order receipts.
- **Unit Tested & Containerized:** Mock-backed service tests (`go test`) and multi-stage Docker Compose setup.

## API Endpoints

| Method | Endpoint | Access | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/register` | Public | Register a new customer account |
| `POST` | `/api/v1/login` | Public | Authenticate and receive a JWT |
| `GET` | `/api/v1/products` | Public | List all store products |
| `POST` | `/api/v1/products` | **Admin Only** | Create a new product |
| `POST` | `/api/v1/orders` | Authenticated | Place/update order with stock locking |
| `GET` | `/api/v1/orders` | Authenticated | View current user's order history |

## Running Locally (Windows / PowerShell)
1. Configure `.env` with `PORT`, `DB_DSN`, and `JWT_SECRET`.
2. Run tests: `go test -v ./...`
3. Start server: `go run ./cmd/api`
4. Open `http://localhost:8080` in your browser.

## Running with Docker
```bash
docker compose up --build