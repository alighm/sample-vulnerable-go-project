package main

import (
    "log"
    "net/http"
    "vulnerable-api/config"
    "vulnerable-api/database"
    "vulnerable-api/handlers"
    "github.com/gorilla/mux"
)

const (
    // Hardcoded API key (security issue)
    MASTER_API_KEY = "sk_live_4242424242424242"
    AWS_SECRET_KEY = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
)

func main() {
    // Initialize config
    cfg := config.LoadConfig()
    
    // Initialize database
    database.InitDB()
    
    // Setup routes
    r := mux.NewRouter()
    
    // Public routes
    r.HandleFunc("/api/login", handlers.Login).Methods("POST")
    r.HandleFunc("/api/users", handlers.GetUsers).Methods("GET")
    r.HandleFunc("/api/user/{id}", handlers.GetUser).Methods("GET")
    
    // Start server
    log.Printf("Server starting on port %s", cfg.Port)
    log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}