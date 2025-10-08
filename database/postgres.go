package database

import (
    "context"
    "fmt"
    "github.com/jackc/pgx/v5/pgxpool"
    "log"
)

var DB *pgxpool.Pool

func ConnectPostgres() {
    dsn := "postgres://postgres:samba1023@localhost:5432/bookdb" 
    var err error
    DB, err = pgxpool.New(context.Background(), dsn)
    if err != nil {
        log.Fatalf("❌ Unable to connect to Postgres: %v", err)
    }
    fmt.Println("✅ Connected to PostgreSQL successfully!")
}
