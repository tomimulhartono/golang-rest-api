# golang-rest-api

Golang REST API with Gin, Gorm, and MySQL.

## Run

```sh
go mod tidy
DATABASE_DSN="root:@tcp(localhost:3306)/golang?parseTime=true" go run ./cmd/server
```

## Endpoints

| Method | Path                 |
| ------ | -------------------- |
| GET    | /api/products        |
| GET    | /api/products/:id    |
| POST   | /api/products        |
| PUT    | /api/products/:id    |
| DELETE | /api/products/:id    |
