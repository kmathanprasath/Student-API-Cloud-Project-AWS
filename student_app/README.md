# student_app

Go REST API deployed on `vm-app-1` and `vm-app-2` (EC2 instances in `network-b`). Uses the Gin web framework and GORM ORM. Accessible publicly via the Network Load Balancer and internally from `vm-connect`.

## Stack

- [Gin](https://github.com/gin-gonic/gin) — HTTP framework
- [GORM](https://gorm.io/) — ORM with PostgreSQL driver
- AWS RDS PostgreSQL (`project-db`)

## Endpoints

| Method | Path                    | Description          |
|--------|-------------------------|----------------------|
| GET    | `/students`             | List all students    |
| GET    | `/students/:roll_no`    | Get student by roll number |
| POST   | `/students`             | Create a student     |
| PUT    | `/students/:roll_no`    | Update a student     |
| DELETE | `/students/:roll_no`    | Delete a student     |
| GET    | `/health`               | Health check         |

## Running Locally

```bash
cd student_app
go run main.go
```

Server starts on port `8084`.

## Configuration

Update the DSN in `initDB()` inside `main.go`:

```go
dsn := "user=<username> host=<db_endpoint> port=5432 password=<password> dbname=studentdb sslmode=require"
```

## Build

```bash
go build -o myapp main.go
./myapp
```

## Dependencies

- `github.com/gin-gonic/gin`
- `gorm.io/gorm`
- `gorm.io/driver/postgres`
- `github.com/lib/pq`
