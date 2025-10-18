package accounts

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"ledger/cmd/util"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetAccount(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	util.Authenticate(w, r)

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var account_id string = r.PathValue("id")

	var account util.Account
	err := pool.QueryRow(r.Context(), "SELECT id, name, currency, balance, created_at, last_updated, snapshot FROM accounts WHERE LOWER(id) = LOWER($1)", account_id).Scan(
		&account.Id,
		&account.Name,
		&account.Currency,
		&account.Balance,
		&account.CreatedAt,
		&account.LastUpdated,
		&account.Snapshot,
	)

	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting account: %v", err), http.StatusInternalServerError)
		return
	}

	// get from database
	// includes computed balance, currency
	// fmt.Fprintf(w, "Hello, %s\n", account)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(account)
}

func GetAccounts(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	util.Authenticate(w, r)

	rows, err := pool.Query(r.Context(), "SELECT * FROM accounts")

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	var accounts []util.Account

	for rows.Next() {
		var account util.Account
		err := rows.Scan(
			&account.Id,
			&account.Name,
			&account.Currency,
			&account.CreatedAt,
			&account.LastUpdated,
			&account.Balance,
			&account.Snapshot)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		accounts = append(accounts, account)
	}

	// get from database
	// includes currency, name, pagination with filters
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(accounts)
}

func GetAccountBalance(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	util.Authenticate(w, r)

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	account_id := r.PathValue("id")

	at := r.URL.Query().Get("at")

	layout := time.RFC3339
	timestamp, time_parse_err := time.Parse(layout, at)

	if time_parse_err != nil {
		http.Error(w, fmt.Sprintf("Invalid date: %v", time_parse_err.Error()), http.StatusBadRequest)
		return
	}

	row := pool.QueryRow(r.Context(), "SELECT snapshot FROM accounts WHERE id = $1", account_id)

	var snapshots []util.AccountSnapshot

	err := row.Scan(&snapshots)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get data: %v", err.Error()), http.StatusInternalServerError)
		return
	}

	var latest_snapshot *util.AccountSnapshot

	for i := range snapshots {
		s := &snapshots[i]
		if s.AsOf.Before(timestamp) {
			if latest_snapshot == nil || s.AsOf.After(latest_snapshot.AsOf) {
				latest_snapshot = s
			}
		}
	}

	// get from database
	// includes computed balance, currency

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(latest_snapshot)
}

func DailyBalance(pool *pgxpool.Pool, ctx context.Context) error {
	rows, err := pool.Query(ctx, "SELECT id, balance FROM accounts")

	if err != nil {
		return err
	}

	defer rows.Close()

	tx, tx_begin_err := pool.Begin(ctx)
	if tx_begin_err != nil {
		return fmt.Errorf("failed to begin transaction: %v", tx_begin_err)
	}

	defer tx.Rollback(ctx)

	var snapshot_metadata SnapshotMetadata

	for rows.Next() {
		err := rows.Scan(&snapshot_metadata.account_id, &snapshot_metadata.balance)
		if err != nil {
			return err
		}

		UpdateSnapshot(ctx, tx, snapshot_metadata.account_id, util.AccountSnapshot{
			CurrentBalance: snapshot_metadata.balance,
			AsOf:           time.Now(),
		})
	}

	commit_err := tx.Commit(ctx)
	if commit_err != nil {
		return fmt.Errorf("failed to commit transaction: %v", commit_err)
	}

	return nil
}

type SnapshotMetadata struct {
	account_id string
	balance    int32
}
