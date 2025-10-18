package transactions

import (
	"encoding/json"
	"net/http"

	"ledger/cmd/util"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetTransaction(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	util.Authenticate(w, r)

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var reference_id string = r.PathValue("id")

	row := pool.QueryRow(r.Context(), "SELECT * FROM transactions WHERE reference_id = $1", reference_id)

	var transaction util.Transaction
	err := row.Scan(&transaction.ReferenceId, &transaction.Amount, &transaction.AccountID, &transaction.CreatedAt, &transaction.Direction)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// includes computed balance, currency
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(transaction)
}

func GetTransactions(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	util.Authenticate(w, r)

	rows, err := pool.Query(r.Context(), "SELECT * FROM transactions")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var transactions []util.Transaction

	for rows.Next() {
		var transaction util.Transaction
		err := rows.Scan(&transaction.ReferenceId, &transaction.Amount, &transaction.AccountID, &transaction.CreatedAt, &transaction.Direction)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		transactions = append(transactions, transaction)
	}

	// TODO: includes currency, name, pagination with filters
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(transactions)
}
