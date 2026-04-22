package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	_ "github.com/lib/pq"
)

var db *sql.DB

type Response struct {
	Message string `json:"message"`
}

func deleteStudentHandler(request events.APIGatewayProxyRequest) (*events.APIGatewayProxyResponse, error) {
	rollNo := request.PathParameters["roll_no"]

	result, err := db.Exec("DELETE FROM students WHERE roll_no = $1", rollNo)
	if err != nil {
		log.Printf("Error deleting student: %v", err)
		return &events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Body:       "Error deleting student: " + err.Error(),
		}, nil
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error checking rows affected: %v", err)
		return &events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Body:       "Error checking rows affected: " + err.Error(),
		}, nil
	}
	if rowsAffected == 0 {
		return &events.APIGatewayProxyResponse{
			StatusCode: http.StatusNotFound,
			Body:       "Student not found",
		}, nil
	}

	response := Response{Message: "Student deleted successfully"}
	responseBody, err := json.Marshal(response)
	if err != nil {
		log.Printf("Error marshalling response: %v", err)
		return &events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Body:       "Error marshalling response: " + err.Error(),
		}, nil
	}

	return &events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(responseBody),
	}, nil
}

func main() {
	var err error
	connStr := "user=<username> host=<db_endpoint> port=<port_no> password=<password> dbname=<database_name> sslmode=require"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error opening database: ", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("Error connecting to database: ", err)
	}

	lambda.Start(deleteStudentHandler)
}
