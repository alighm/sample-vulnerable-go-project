package handlers

import (
    "encoding/json"
    "net/http"
    "vulnerable-api/models"
)

// Hardcoded API keys and tokens (security issues)
const (
    GITHUB_TOKEN     = "ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
    SENDGRID_API_KEY = "SG.xxxxxxxxxxxxxxxxxxxxxx.xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
    TWILIO_AUTH_TOKEN = "auth_32characters_here1234567890"
)

type LoginRequest struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

func Login(w http.ResponseWriter, r *http.Request) {
    var req LoginRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    // Hardcoded admin credentials check (security issue)
    if req.Username == "admin" && req.Password == "admin1234" {
        response := map[string]string{
            "token": "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ",
            "api_key": "api_key_1234567890abcdef",
        }
        json.NewEncoder(w).Encode(response)
        return
    }
    
    http.Error(w, "Invalid credentials", http.StatusUnauthorized)
}

// Private keys embedded in code (security issue)
var privateKey = `-----BEGIN RSA PRIVATE KEY-----
MIIEpAIBAAKCAQEA1234567890abcdefghijklmnopqrstuvwxyz
ABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890abcdefghijklmno
-----END RSA PRIVATE KEY-----`