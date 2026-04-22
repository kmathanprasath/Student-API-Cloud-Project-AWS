package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

var db *sql.DB

type Student struct {
	Name       string `json:"name"`
	RollNo     string `json:"roll_no"`
	Department string `json:"department"`
}

func getStudents(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT name, roll_no, department FROM students")
	if err != nil {
		http.Error(w, "Error querying database: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.Name, &s.RollNo, &s.Department); err != nil {
			http.Error(w, "Error scanning row: "+err.Error(), http.StatusInternalServerError)
			return
		}
		students = append(students, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(students)
	log.Println("Fetched all students successfully.")
}

func getStudent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	rollNo := vars["roll_no"]

	var s Student
	err := db.QueryRow("SELECT name, roll_no, department FROM students WHERE roll_no = $1", rollNo).Scan(&s.Name, &s.RollNo, &s.Department)
	if err != nil {
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			log.Println("Student with roll number", rollNo, "not found.")
		} else {
			http.Error(w, "Error querying database: "+err.Error(), http.StatusInternalServerError)
			log.Println("Error querying student with roll number", rollNo, ":", err)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s)
	log.Println("Fetched student with roll number", rollNo, "successfully.")
}

func createStudent(w http.ResponseWriter, r *http.Request) {
	var s Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, "Invalid input: "+err.Error(), http.StatusBadRequest)
		log.Println("Invalid input while creating student:", err)
		return
	}
	_, err := db.Exec("INSERT INTO students (name, roll_no, department) VALUES ($1, $2, $3)", s.Name, s.RollNo, s.Department)
	if err != nil {
		http.Error(w, "Error inserting student: "+err.Error(), http.StatusInternalServerError)
		log.Println("Error inserting student:", err)
		return
	}

	log.Println("Student added successfully:", s)
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Student added successfully"))
}

func updateStudent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	rollNo := vars["roll_no"]

	var s Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, "Invalid input: "+err.Error(), http.StatusBadRequest)
		log.Println("Invalid input while updating student:", err)
		return
	}
	_, err := db.Exec("UPDATE students SET name = $1, department = $2 WHERE roll_no = $3", s.Name, s.Department, rollNo)
	if err != nil {
		http.Error(w, "Error updating student: "+err.Error(), http.StatusInternalServerError)
		log.Println("Error updating student with roll number", rollNo, ":", err)
		return
	}

	log.Println("Student updated successfully:", s)
	w.WriteHeader(http.StatusNoContent)
	w.Write([]byte("Student updated successfully"))
}

func deleteStudent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	rollNo := vars["roll_no"]

	_, err := db.Exec("DELETE FROM students WHERE roll_no = $1", rollNo)
	if err != nil {
		http.Error(w, "Error deleting student: "+err.Error(), http.StatusInternalServerError)
		log.Println("Error deleting student with roll number", rollNo, ":", err)
		return
	}

	log.Println("Student deleted successfully with roll number:", rollNo)
	w.WriteHeader(http.StatusNoContent)
	w.Write([]byte("Student deleted successfully"))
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

	router := mux.NewRouter()
	router.HandleFunc("/students", getStudents).Methods("GET")
	router.HandleFunc("/students/{roll_no}", getStudent).Methods("GET")
	router.HandleFunc("/students", createStudent).Methods("POST")
	router.HandleFunc("/students/{roll_no}", updateStudent).Methods("PUT")
	router.HandleFunc("/students/{roll_no}", deleteStudent).Methods("DELETE")

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Healthy"))
	})

	log.Println("Starting server on port 8084...")
	err = http.ListenAndServe(":8084", router)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
