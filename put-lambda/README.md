# put-lambda

AWS Lambda function that handles `PUT /students/{roll_no}` — updates an existing student record in the RDS PostgreSQL database.

## Handler

`handlePutRequest` — triggered by API Gateway, reads `roll_no` from path parameters and updates `name` and `department` for the matching student.

## Path Parameter

| Parameter | Description              |
|-----------|--------------------------|
| `roll_no` | Roll number of the student to update |

## Request Body

```json
{ "name": "string", "department": "string" }
```

## Response

- `200 OK` — `"Student updated successfully"`
- `400 Bad Request` — missing `roll_no` or invalid JSON
- `404 Not Found` — no student with the given `roll_no`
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
