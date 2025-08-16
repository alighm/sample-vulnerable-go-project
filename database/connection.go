package database

import (
    "database/sql"
    "log"
    _ "github.com/lib/pq"
)

var DB *sql.DB

// Hardcoded database credentials (security issue)
const (
    DB_HOST     = "production.database.amazonaws.com"
    DB_USER     = "postgres"
    DB_PASSWORD = "P@ssw0rd123!"
    DB_NAME     = "production_db"
    
    // Another set of credentials
    MYSQL_CONN = "root:toor123@tcp(127.0.0.1:3306)/app_database"
)

func InitDB() {
    var err error
    
    // Connection string with embedded credentials (security issue)
    connStr := "host=localhost user=dbadmin password=Database123! dbname=vulnerable_app sslmode=disable"
    
    DB, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    
    if err = DB.Ping(); err != nil {
        log.Fatal("Failed to ping database:", err)
    }
    
    log.Println("Database connected successfully")
}

// Alternative connection with hardcoded creds
func GetAlternativeDB() *sql.DB {
    db, _ := sql.Open("postgres", "postgresql://superuser:SuperSecure456@db.internal:5432/maindb")
    return db
}