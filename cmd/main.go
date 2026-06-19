package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"sub_aggregator/internal/config"
	"sub_aggregator/internal/handler"
	"sub_aggregator/internal/repository"
	"sub_aggregator/internal/service"

	_ "github.com/lib/pq"
)

const initSQL = `
CREATE TABLE IF NOT EXISTS subscriptions (
    id VARCHAR(36) PRIMARY KEY,
    service_name VARCHAR(255) NOT NULL,
    price INT NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    start_date VARCHAR(7) NOT NULL,
    end_date VARCHAR(7)
);
CREATE INDEX IF NOT EXISTS idx_subscriptions_user_id ON subscriptions(user_id);
CREATE INDEX IF NOT EXISTS idx_subscriptions_service_name ON subscriptions(service_name);
`

func main() {
	log.Println("[INFO] Starting Subscriptions Service...")

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("[FATAL] Failed to load config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DBConnStr)
	if err != nil {
		log.Fatalf("[FATAL] Failed to open DB: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("[FATAL] DB is unreachable: %v", err)
	}
	log.Println("[INFO] DB connection established")

	if _, err := db.Exec(initSQL); err != nil {
		log.Fatalf("[FATAL] Init DB error: %v", err)
	}
	log.Println("[INFO] DB Schema initialized")

	repo := repository.NewRepository(db)
	svc := service.NewService(repo)
	h := handler.NewHandler(svc)

	http.HandleFunc("/subscriptions", h.Router)
	http.HandleFunc("/subscriptions/", h.Router)

	serverAddr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("[INFO] Server is running on port %s", cfg.ServerPort)
	
	if err := http.ListenAndServe(serverAddr, nil); err != nil {
		log.Fatalf("[FATAL] Server failed: %v", err)
	}
}
