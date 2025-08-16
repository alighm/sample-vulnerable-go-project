package models

import "time"

type User struct {
    ID        int       `json:"id"`
    Username  string    `json:"username"`
    Email     string    `json:"email"`
    Password  string    `json:"-"`
    APIKey    string    `json:"api_key"`
    CreatedAt time.Time `json:"created_at"`
}

// Cloud service credentials (security issues)
const (
    AWS_ACCESS_KEY_ID     = "AKIAIOSFODNN7EXAMPLE"
    AWS_SECRET_ACCESS_KEY = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
    AZURE_CLIENT_SECRET   = "8Q~xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
    GCP_API_KEY          = "AIzaSyDxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
)

// Database URLs with embedded credentials
var (
    ElasticsearchURL = "https://elastic:elastic123@localhost:9200"
    RedisURL        = "redis://:password123@localhost:6379/0"
    CassandraURL    = "cassandra://cassandra:cassandra@localhost:9042/keyspace"
)