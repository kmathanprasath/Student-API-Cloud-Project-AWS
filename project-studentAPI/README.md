# project-studentAPI

Go REST API using the Gorilla Mux router and raw `database/sql`. An alternative EC2 deployment variant of the Student API.

## Stack

- [Gorilla Mux](https://github.com/gorilla/mux) — HTTP router
- `database/sql` with `lib/pq` PostgreSQL driver
- AWS RDS PostgreSQL (`project-db`)

## Endpoints

| Method | Path                    | Description          |
|--------|-------------------------|----------------------|
| GET    | `/students`             | List all students    |
| GET    | `/students/{roll_no}`   | Get student by roll number |
| POST   | `/students`             | Create a student     |
| PUT    | `/students/{roll_no}`   | Update a student     |
| DELETE | `/students/{roll_no}`   | Delete a student     |
| GET    | `/health`               | Health check         |

## Running Locally

```bash
cd project-studentAPI
go run main.go
```

Server starts on port `8084`.

## Configuration

Update the connection string in `main()` inside `main.go`:

```go
connStr := "user=<username> host=<db_endpoint> port=<port_no> password=<password> dbname=<database_name> sslmode=require"
```

## Build

```bash
go build -o myapp main.go
./myapp
```

## Dependencies

- `github.com/gorilla/mux`
- `github.com/lib/pq`
