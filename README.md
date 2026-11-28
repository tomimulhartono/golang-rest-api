<div align="center">

<img src="docs/screenshots/banner.png" alt="golang-rest-api" width="100%">

### A small, clean products REST API in Go

Gin for routing, Gorm for the model and auto-migrations, MySQL for storage.

![Go](https://img.shields.io/badge/Go_1.27-00ADD8?style=flat-square&logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin_1.12-008ECF?style=flat-square&logo=gin&logoColor=white)
![Gorm](https://img.shields.io/badge/Gorm_1.31-00ADD8?style=flat-square)
![MySQL](https://img.shields.io/badge/MySQL-4479A1?style=flat-square&logo=mysql&logoColor=white)
![JSON](https://img.shields.io/badge/API-JSON-000000?style=flat-square&logo=json&logoColor=white)

</div>

---

## ✨ Highlights

- ⚡ **Zero setup for the schema.** `AutoMigrate` creates the `products` table on start.
- 🧱 **Standard Go layout.** `cmd/server` for the entry point, `internal/` for database and domain code.
- ✅ **Validated input.** `product_name` is required (`binding:"required"`); bad JSON returns `400`.
- 🔒 **Safe by default.** Clients cannot set `id` on create or update, missing rows return `404`, and database errors are logged but never leaked (`500 Internal server error.`).
- 🌐 **No trusted proxies.** `SetTrustedProxies(nil)`, so client IPs cannot be spoofed with headers.

## 🧭 Architecture

```mermaid
flowchart LR
    C([HTTP client]) -->|JSON| R["Gin router<br/>/api/products"]
    R --> H["product.Handler<br/>Index · Show · Create · Update · Delete"]
    H -->|Gorm| DB[("MySQL<br/>products")]
```

## 📡 Endpoints

| Method | Path | Body | Success |
| --- | --- | --- | --- |
| `GET` | `/api/products` | – | `200` `{ "products": [ … ] }` |
| `GET` | `/api/products/:id` | – | `200` `{ "products": { … } }` |
| `POST` | `/api/products` | `{ "product_name", "description" }` | `201` `{ "products": { … } }` |
| `PUT` | `/api/products/:id` | `{ "product_name", "description" }` | `200` `{ "message": … }` |
| `DELETE` | `/api/products/:id` | – | `200` `{ "message": … }` |

The `Product` model:

```go
type Product struct {
    ID          int64  `json:"id"`
    ProductName string `json:"product_name" binding:"required"` // varchar(300)
    Description string `json:"description"`                     // text
}
```

## 🧪 Try it with curl

```sh
# create
curl -X POST localhost:8080/api/products \
     -H "Authorization: Bearer $API_TOKEN" \
     -H "Content-Type: application/json" \
     -d '{"product_name":"Mechanical Keyboard","description":"75% layout, hot-swap"}'
# => 201 {"products":{"id":1,"product_name":"Mechanical Keyboard","description":"75% layout, hot-swap"}}

# list
curl localhost:8080/api/products

# update
curl -X PUT localhost:8080/api/products/1 \
     -H "Authorization: Bearer $API_TOKEN" \
     -H "Content-Type: application/json" \
     -d '{"product_name":"Mechanical Keyboard v2"}'
# => 200 {"message":"The data has been successfully updated."}

# delete
curl -X DELETE localhost:8080/api/products/1 -H "Authorization: Bearer $API_TOKEN"
# => 200 {"message":"Successfully deleted the data."}

# not found
curl localhost:8080/api/products/999
# => 404 {"message":"Data not found."}

# write without a valid token
curl -X DELETE localhost:8080/api/products/1
# => 401 {"message":"Unauthorized."}
```

## 🚀 Getting started

Requirements: Go 1.27+ and a MySQL or MariaDB database named `golang`.

```sh
go mod download
export API_TOKEN="$(openssl rand -hex 32)"   # required for POST/PUT/DELETE
DATABASE_DSN="root:@tcp(localhost:3306)/golang?parseTime=true" go run ./cmd/server
```

The server listens on `:8080` (set `PORT` to change it). If `DATABASE_DSN` is not set, it falls back to `root:@tcp(localhost:3306)/golang?parseTime=true`.

## 🔐 Security

- Read routes are public. `POST`, `PUT` and `DELETE` need `Authorization: Bearer <API_TOKEN>`, compared in constant time. If `API_TOKEN` is unset, every write returns `401` (fail closed).
- Request bodies are capped at 1 MB, `product_name` at 300 characters and `description` at 10,000.
- `:id` must be numeric, and all queries are parameterized through Gorm.
- The HTTP server sets read, write, header and idle timeouts and shuts down gracefully.
- CI runs `go vet`, the tests and `govulncheck` on every push.

## 📁 Project structure

```
cmd/server/main.go           config, auto-migration, HTTP server
internal/server/             routes, auth, body limit, headers (+ tests)
internal/database/           MySQL connection via Gorm (DATABASE_DSN)
internal/product/
  product.go                 model
  handler.go                 CRUD handlers and error handling
```
