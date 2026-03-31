package main

import (
	"log"
	"net/http"

	"go-rest-api/internal/database"
	"go-rest-api/internal/handlers"
	"go-rest-api/internal/middleware"

	"github.com/gorilla/mux"
)

func main() {
	database.Connect()

	r := mux.NewRouter()

	r.Use(middleware.Logger)

	r.HandleFunc("/users", handlers.CreateUser).Methods("POST")
	r.HandleFunc("/users", handlers.GetUsers).Methods("GET")
	r.HandleFunc("/users/{id}", handlers.GetUser).Methods("GET")
	r.HandleFunc("/users/{id}", handlers.DeleteUser).Methods("DELETE")

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", r)
}
