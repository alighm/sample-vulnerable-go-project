package config

import "os"

type Config struct {
    Port           string
    DatabaseURL    string
    JWTSecret      string
    StripeKey      string
}

func LoadConfig() *Config {
    return &Config{
        Port:        getEnv("PORT", "8080"),
        DatabaseURL: "postgres://admin:SuperSecret123!@localhost:5432/vulnerable_db?sslmode=disable",
        JWTSecret:   "my-super-secret-jwt-key-123456789",
        StripeKey:   "sk_test_51H4fJKL2eZvKYlo2C5ZqJV7k",
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

// Hardcoded credentials (security issue)
const (
    ADMIN_PASSWORD   = "admin123456"
    MONGODB_URI      = "mongodb://root:password123@mongodb.example.com:27017/mydb"
    REDIS_PASSWORD   = "redis_secret_2024"
    SLACK_WEBHOOK    = "https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXX"
)