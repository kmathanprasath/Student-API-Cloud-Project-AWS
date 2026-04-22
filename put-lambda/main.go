package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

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

func init() {
	var err error
	connStr := "user=<username> host=<db_endpoint> port=<port_no> password=<password> dbname=<database_name> sslmode=require"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error opening database: ", err)
	}
	err = db.Ping()
	if err != nil {
		log.Fatal("Error connecting to database: ", err)
	}
}

func handlePutRequest(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	rollNo := req.PathParameters["roll_no"]

	if rollNo == "" {
		return events.APIGatewayProxyResponse{
			StatusCode: 400,
			Body:       "Missing roll_no in path parameters",
		}, nil
	}

	var student Student
	err := json.Unmarshal([]byte(req.Body), &student)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 400,
			Body:       fmt.Sprintf("Invalid input: %s", err),
		}, nil
	}

	log.Printf("Updating student with rollNo: %s, Name: %s, Department: %s", rollNo, student.Name, student.Department)

	result, err := db.Exec("UPDATE students SET name = $1, department = $2 WHERE roll_no = $3", student.Name, student.Department, rollNo)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       fmt.Sprintf("Error updating student: %s", err),
		}, nil
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       fmt.Sprintf("Error checking rows affected: %s", err),
		}, nil
	}

	if rowsAffected == 0 {
		return events.APIGatewayProxyResponse{
			StatusCode: 404,
			Body:       "Student not found",
		}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       "Student updated successfully",
	}, nil
}

func main() {
	lambda.Start(handlePutRequest)
}
