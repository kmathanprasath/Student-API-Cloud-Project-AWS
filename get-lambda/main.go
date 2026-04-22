package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	_ "github.com/lib/pq"
)

var db *sql.DB

type Student struct {
	Name       string `json:"name"`
	RollNo     string `json:"roll_no"`
	Department string `json:"department"`
}

func connectToDB() (*sql.DB, error) {
	connStr := "user=<username> host=<db_endpoint> port=<port_no> password=<password> dbname=<database_name> sslmode=require"
	return sql.Open("postgres", connStr)
}

func getStudentsHandler(ctx context.Context) (events.APIGatewayProxyResponse, error) {
	var students []Student

	db, err := connectToDB()
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       fmt.Sprintf("Error opening database: %s", err.Error()),
		}, nil
	}
	defer db.Close()

	rows, err := db.Query("SELECT name, roll_no, department FROM students")
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       fmt.Sprintf("Error querying database: %s", err.Error()),
		}, nil
	}
	defer rows.Close()

	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.Name, &s.RollNo, &s.Department); err != nil {
			return events.APIGatewayProxyResponse{
				StatusCode: 500,
				Body:       fmt.Sprintf("Error scanning row: %s", err.Error()),
			}, nil
		}
		students = append(students, s)
	}

	body, err := json.Marshal(students)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       fmt.Sprintf("Error marshalling JSON: %s", err.Error()),
		}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       string(body),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}

func main() {
	lambda.Start(getStudentsHandler)
}
