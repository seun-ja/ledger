package main

import (
	"context"
	"log"
	"os"
	"time"

	"ledger/cmd/accounts"
	"ledger/cmd/db"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	pool := db.InitDB(dbURL)

	ctx := context.Background()
	for {
		if err := accounts.DailyBalance(pool, ctx); err != nil {
			log.Printf("DailyBalance error: %v\n", err)
		} else {
			log.Println("DailyBalance completed successfully")
		}

		time.NewTicker(24 * time.Hour)
	}
}
