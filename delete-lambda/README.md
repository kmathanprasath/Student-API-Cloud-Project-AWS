# delete-lambda

AWS Lambda function that handles `DELETE /students/{roll_no}` — removes a student record from the RDS PostgreSQL database.

## Handler

`deleteStudentHandler` — triggered by API Gateway, reads `roll_no` from path parameters and deletes the matching student row.

## Path Parameter

| Parameter | Description              |
|-----------|--------------------------|
| `roll_no` | Roll number of the student to delete |

## Response

- `200 OK` — `{ "message": "Student deleted successfully" }`
- `404 Not Found` — no student with the given `roll_no`
- `500 Internal Server Error` — database error

## Build & Deploy

```bash
GOOS=linux GOARCH=arm64 go build -o bootstrap main.go
zip function.zip bootstrap
```

Upload `function.zip` to the Lambda function via AWS Console or Terraform.

## Configuration

Set the database connection string in `main()` inside `main.go`:

```
user=<username> host=<db_endpoint> port=<port_no> password=<password> dbname=<database_name> sslmode=require
```

## Dependencies

- `github.com/aws/aws-lambda-go`
- `github.com/lib/pq`
