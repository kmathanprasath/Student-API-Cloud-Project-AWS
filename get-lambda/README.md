# get-lambda

AWS Lambda function that handles `GET /students` — fetches all student records from the RDS PostgreSQL database.

## Handler

`getStudentsHandler` — triggered by API Gateway, queries the `students` table and returns a JSON array.

## Response

```json
[
  { "name": "string", "roll_no": "string", "department": "string" }
]
```

## Build & Deploy

```bash
GOOS=linux GOARCH=arm64 go build -o bootstrap main.go
zip function.zip bootstrap
```

Upload `function.zip` to the Lambda function via AWS Console or Terraform.

## Configuration

Set the database connection string in `connectToDB()` inside `main.go`:

```
user=<username> host=<db_endpoint> port=<port_no> password=<password> dbname=<database_name> sslmode=require
```

## Dependencies

- `github.com/aws/aws-lambda-go`
- `github.com/lib/pq`
