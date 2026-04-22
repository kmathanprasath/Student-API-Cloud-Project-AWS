# post-lambda

AWS Lambda function that handles `POST /students` — inserts a new student record into the RDS PostgreSQL database.

## Handler

`handlePostRequest` — triggered by API Gateway, parses the request body and inserts the student into the `students` table.

## Request Body

```json
{ "name": "string", "roll_no": "string", "department": "string" }
```

## Response

- `201 Created` — `"Student added successfully"`
- `400 Bad Request` — invalid JSON body
- `500 Internal Server Error` — database error

## Build & Deploy

```bash
GOOS=linux GOARCH=arm64 go build -o bootstrap main.go
zip function.zip bootstrap
```

Upload `function.zip` to the Lambda function via AWS Console or Terraform.

## Configuration

Set the database connection string in the `init()` function inside `main.go`:

```
user=<username> host=<db_endpoint> port=<port_no> password=<password> dbname=<database_name> sslmode=require
```

## Dependencies

- `github.com/aws/aws-lambda-go`
- `github.com/lib/pq`
