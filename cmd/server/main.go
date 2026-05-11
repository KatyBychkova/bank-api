package main

import (
	"bank-api/internal/handlers"
	"bank-api/internal/middleware"
	"bank-api/internal/repository"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {

    repository.ConnectDB()

    r := mux.NewRouter()

    r.HandleFunc("/register", handlers.Register).Methods("POST")

    r.HandleFunc("/login", handlers.Login).Methods("POST")

    r.HandleFunc("/health", handlers.HealthCheck).Methods("GET")

    protected := r.PathPrefix("/").Subrouter()

    protected.Use(middleware.AuthMiddleware)

    protected.HandleFunc("/accounts", handlers.GetAccounts).Methods("GET")

    protected.HandleFunc("/accounts", handlers.CreateAccount).Methods("POST")

    protected.HandleFunc("/transfer", handlers.Transfer).Methods("POST")

    protected.HandleFunc("/cards", handlers.CreateCard).Methods("POST")

    protected.HandleFunc("/cbr-rate", handlers.GetCBRRate).Methods("GET")

    protected.HandleFunc("/send-email", handlers.SendTestEmail).Methods("GET")
    
    protected.HandleFunc("/credits", handlers.CreateCredit).Methods("POST")

    log.Println("Server started on :8080")

    log.Fatal(http.ListenAndServe(":8080", r))
}