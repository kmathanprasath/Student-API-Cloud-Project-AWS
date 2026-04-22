package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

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

func handlePostRequest(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var student Student
	err := json.Unmarshal([]byte(req.Body), &student)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusBadRequest,
			Body:       fmt.Sprintf("Invalid input: %s", err),
		}, nil
	}

	_, err = db.Exec("INSERT INTO students (name, roll_no, department) VALUES ($1, $2, $3)", student.Name, student.RollNo, student.Department)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Body:       fmt.Sprintf("Error inserting student: %s", err),
		}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusCreated,
		Body:       "Student added successfully",
	}, nil
}

func main() {
	lambda.Start(handlePostRequest)
}
