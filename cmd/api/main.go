package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"ledger/cmd/accounts"
	"ledger/cmd/db"
	"ledger/cmd/transactions"
	"ledger/cmd/type_sense"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found or couldn't load it")
	}

	typeSenseApiKey := os.Getenv("TYPESENSE_API_KEY")
	dbURL := os.Getenv("DATABASE_URL")

	var pool = db.InitDB(dbURL)

	typeSenseClient := type_sense.New(typeSenseApiKey, ":8080")

	typeSenseClient.IndexAccounts()
	typeSenseClient.IndexTransactions()

	// Accounts
	http.HandleFunc("/accounts/{id}", func(w http.ResponseWriter, r *http.Request) {
		accounts.GetAccount(w, r, pool)
	})
	http.HandleFunc("/accounts", func(w http.ResponseWriter, r *http.Request) {
		handleAccounts(w, r, pool, typeSenseClient)
	})

	// Transactions
	http.HandleFunc("/transactions/{id}", func(w http.ResponseWriter, r *http.Request) {
		transactions.GetTransaction(w, r, pool)
	})
	http.HandleFunc("/transactions", func(w http.ResponseWriter, r *http.Request) {
		handleTransactions(w, r, pool, typeSenseClient)
	})

	// Balances
	http.HandleFunc("/accounts/{id}/balance", func(w http.ResponseWriter, r *http.Request) {
		accounts.GetAccountBalance(w, r, pool)
	})

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}

func handleTransactions(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, typeSenseClient type_sense.TypeSenseClient) {
	switch r.Method {
	case http.MethodPost:
		transactions.InitiateTransaction(w, r, pool, typeSenseClient)
	case http.MethodGet:
		transactions.GetTransactions(w, r, pool)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
}

func handleAccounts(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, typeSenseClient type_sense.TypeSenseClient) {
	switch r.Method {
	case http.MethodPost:
		accounts.CreateAccount(w, r, pool, typeSenseClient)
	case http.MethodGet:
		accounts.GetAccounts(w, r, pool)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
}
