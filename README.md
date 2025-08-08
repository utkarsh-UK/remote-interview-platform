# 🧑‍💻 Remote Interview Platform (Golang API)

A high-performance, scalable backend API for conducting remote technical interviews — built using **Go**, **Gin**, and **PostgreSQL**. This project follows clean architecture principles and is optimized for extensibility, testability, and deployment readiness.

---

## 🚀 Features

- RESTful API using [Gin](https://github.com/gin-gonic/gin)
- Modular architecture (`cmd`, `internal`, `pkg`)
- PostgreSQL integration with migration-ready structure
- Environment-based config support via `.env`
- JWT authentication scaffold
- Docker-ready (optional)
- Clean code separation of concerns: delivery, service, repository

---

## 📁 Folder Structure

```
remote-interview-platform/
├── cmd/                    # Application entrypoints
│   └── server/             # main.go - starts the web server
├── internal/               # Application core (not exposed outside)
│   ├── http/               # Centralized Gin router setup
│   └── user/               # "User" domain logic
│       ├── delivery/       # HTTP handlers (Gin routes)
│       ├── service/        # Business logic layer
│       └── repository/     # DB access layer
├── pkg/                    # Shared utility packages (can be reused elsewhere)
│   └── response/           # Unified API response utilities
├── config/                 # Configuration files (YAML, etc.)
├── api/                    # OpenAPI / Swagger specs
├── test/                   # Integration or E2E tests
├── .env.example            # Template for environment variables
├── go.mod                  # Go module definition
└── README.md               # You're here 🚀
```

---

## 🖼️ Folder Diagram

```
.
├── cmd
│   └── server
│       └── main.go         --> starts the server
├── internal
│   ├── http
│   │   └── router.go       --> defines all API routes using Gin
│   └── user
│       ├── delivery        --> Gin route handlers
│       ├── service         --> business logic
│       └── repository      --> database queries
├── pkg
│   └── response            --> helper functions for JSON responses
├── config
│   └── config.yaml         --> YAML config (optional if using .env)
├── test
│   └── integration         --> integration test files
├── api
│   └── openapi.yaml        --> OpenAPI documentation
├── .env.example            --> env variable template
└── go.mod                  --> module + dependencies
```

---

## 🛠️ Getting Started

### 1. Clone the repo

```bash
git clone https://github.com/yourusername/remote-interview-platform.git
cd remote-interview-platform
```

### 2. Setup environment

Create your `.local.env` file:

```bash
cp .env.example .local.env
```

Then populate it with your local DB config, ports, etc.

### 3. Install dependencies

```bash
go mod tidy
```

### 4. Run the server

```bash
ENV=local go run cmd/server/main.go
```

Server will start on `http://localhost:8080`.

---

## 🔌 Sample API Endpoint

### `GET /users`

Fetch all users.

```bash
curl http://localhost:8080/users
```

---

## 🧪 Running Tests

```bash
go test ./...
```

---

## 🔐 Environment Configuration

Supports multiple environments via `.env` files:

| File        | Purpose              |
|-------------|----------------------|
| `.local.env` | For local development |
| `.prod.env`  | For production deploy |
| `.env.example` | Template for setup   |

You can load a specific env like this:

```bash
ENV=production go run cmd/server/main.go
```

---

## 📦 Docker (Optional)

You can Dockerize this app using a simple Dockerfile and compose for DB. Want one included? Let me know.

---

## 🤝 Contributing

1. Fork this repo
2. Create a new branch: `feat/my-feature`
3. Make your changes and test
4. Open a PR with a clear title and description

---

## 📜 License

MIT — feel free to use and build on top of it.

---

## 🙋‍♂️ Questions?

Feel free to open an issue or reach out.

Happy coding! 🚀
