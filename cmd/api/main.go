package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Pizzaro-org/auth-service/internal/auth"
	"github.com/Pizzaro-org/auth-service/internal/server"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("could not configure database")
	}
	defer db.Close()
	token := os.Getenv("SERVICE_TOKEN")
	if token == "" {
		log.Fatal("SERVICE_TOKEN is required")
	}
	api := http.NewServeMux()
	auth.RegisterAdmin(api, db)
	key := os.Getenv("OTP_SECRET")
	if len(key) < 32 || key == token {
		log.Fatal("Set a separate OTP_SECRET of at least 32 bytes")
	}
	auth.RegisterOTP(api, db, []byte(key))
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           server.New(db, api, token),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
