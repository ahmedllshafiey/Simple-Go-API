# Go REST API (PostgreSQL)

A Educational REST API built with Go, featuring:

- Clean project structure
- CRUD operations (Users)
- PostgreSQL database
- Middleware (logging)
- HTTP test file (`user.http`)

---

## Getting Started

### 1. Clone the project

```bash
git clone <your-repo-url>
cd go-rest-api
```

---

### 2. Run with Go

```bash
cd src/go run main.g
```

App will be available at:

```
http://localhost:8080
```

---

### 3. Database

PostgreSQL runs automatically via Docker.

Default credentials:

- User: `postgres`
- Password: `postgres`
- DB: `goapi`

---

## User Endpoints

| Method | Endpoint    | Description    |
| ------ | ----------- | -------------- |
| POST   | /users      | Create user    |
| GET    | /users      | Get all users  |
| GET    | /users/{id} | Get user by ID |
| DELETE | /users/{id} | Delete user    |

---

## API Testing

Use the included:

```
user.http
```

Works with:

- VS Code REST Client
- JetBrains IDEs

---

## Project Structure

```
cmd/
  main.go

internal/
  handlers/
  models/
  middleware/
  database/
```

---

## Tech Stack

- Go (net/http)
- Gorilla Mux
- PostgreSQL

---

## Future Improvements

- Refresh tokens
- JWT Authentication (Register/Login)
- Swagger / OpenAPI docs
- Docker & Docker Compose
- Unit & integration tests
- Deployment (AWS / Fly.io / Render)
- Environment config (.env)

---

## Contributing

Pull requests are welcome. For major changes, open an issue first.

---

## License

This project is licensed under the MIT License.
