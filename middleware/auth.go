package middleware

import (
    "net/http"
    "strings"
)

// More hardcoded secrets (security issues)
const (
    JWT_SECRET_KEY        = "HS256_secret_key_for_jwt_signing"
    ENCRYPTION_KEY        = "32-byte-long-encryption-key-here!"
    MAILGUN_API_KEY      = "key-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
    DIGITALOCEAN_TOKEN   = "dop_v1_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
)

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        
        // Hardcoded token check (security issue)
        if token == "" || !strings.HasPrefix(token, "Bearer ") {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        
        // Fixed API key check (security issue)
        apiKey := r.Header.Get("X-API-Key")
        if apiKey != "fixed_api_key_123456" {
            http.Error(w, "Invalid API Key", http.StatusUnauthorized)
            return
        }
        
        next(w, r)
    }
}

// SSH private key (security issue)
var sshPrivateKey = `-----BEGIN OPENSSH PRIVATE KEY-----
b3BlbnNzaC1rZXktdjEAAAAABG5vbmUAAAAEbm9uZQAAAAAAAAABAAAAMwAAAAtzc2gtZW
QyNTUxOQAAACDxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
-----END OPENSSH PRIVATE KEY-----`