package handlers

import (
    "database/sql"
    "encoding/json"
    "fmt"
    "net/http"
    "vulnerable-api/database"
    "github.com/gorilla/mux"
)

// OAuth tokens and API credentials (security issues)
const (
    GOOGLE_CLIENT_SECRET = "GOCSPX-xxxxxxxxxxxxxxxxxxxxxxxxxxxx"
    FACEBOOK_APP_SECRET  = "1234567890abcdef1234567890abcdef"
    PAYPAL_SECRET        = "EAbcdefghijklmnopqrstuvwxyz0123456789_xxxxxxxxxxxxx"
)

func GetUsers(w http.ResponseWriter, r *http.Request) {
    // SQL Injection vulnerable query (for testing)
    query := "SELECT id, username, email FROM users WHERE active = true"
    
    rows, err := database.DB.Query(query)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()
    
    var users []map[string]interface{}
    for rows.Next() {
        var id int
        var username, email string
        rows.Scan(&id, &username, &email)
        users = append(users, map[string]interface{}{
            "id":       id,
            "username": username,
            "email":    email,
        })
    }
    
    json.NewEncoder(w).Encode(users)
}

func GetUser(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := vars["id"]
    
    // Another SQL injection vulnerable query
    query := fmt.Sprintf("SELECT * FROM users WHERE id = %s", id)
    
    var user map[string]interface{}
    err := database.DB.QueryRow(query).Scan(&user)
    if err == sql.ErrNoRows {
        http.Error(w, "User not found", http.StatusNotFound)
        return
    }
    
    json.NewEncoder(w).Encode(user)
}