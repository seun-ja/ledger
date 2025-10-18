package accounts

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/oklog/ulid/v2"

	"ledger/cmd/type_sense"
	"ledger/cmd/util"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateAccount(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, typeSenseClient type_sense.TypeSenseClient) {
	util.Authenticate(w, r)

	var create_account_request CreateAccountRequest

	if err := json.NewDecoder(r.Body).Decode(&create_account_request); err != nil {
		error := util.ExpectedAccountCreationRequestData(err)
		http.Error(w, error.Message, error.Code)
		return
	}

	tx, tx_begin_err := pool.Begin(r.Context())
	if tx_begin_err != nil {
		http.Error(w, fmt.Sprintf("failed to begin transaction: %v", tx_begin_err.Error()), http.StatusInternalServerError)
		return
	}

	defer tx.Rollback(r.Context())

	t := time.Now()
	entropy := ulid.Monotonic(rand.New(rand.NewSource(t.UnixNano())), 0)
	accountID := ulid.MustNew(ulid.Timestamp(t), entropy).String()

	_, tx_exec_err := tx.Exec(r.Context(), "INSERT INTO accounts (id, name, currency, balance) VALUES ($1, $2, $3, $4)", accountID, create_account_request.Name, create_account_request.Currency, create_account_request.Balance)
	if tx_exec_err != nil {
		http.Error(w, fmt.Sprintf("failed to insert account: %v", tx_exec_err), http.StatusInternalServerError)
		return
	}

	err := tx.Commit(r.Context())
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to commit transaction: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	// create account in database
	new_account := util.Account{
		Id:          accountID,
		Name:        create_account_request.Name,
		Currency:    create_account_request.Currency,
		CreatedAt:   time.Now(),
		LastUpdated: time.Now(),
		Balance:     create_account_request.Balance,
	}

	type_sense_err := typeSenseClient.Upsert("accounts", util.AccountSearchDocument{
		Id:   accountID,
		Name: create_account_request.Name,
	})

	if type_sense_err != nil {
		log.Printf("failed to upsert TypeSense: %v", type_sense_err)
	}

	json.NewEncoder(w).Encode(new_account)
}

func UpdateAccount(w http.ResponseWriter, r *http.Request, tx pgx.Tx, accountID string, value int32, credit string) {
	var query string
	if credit == "credit" {
		query = "UPDATE accounts SET balance = balance + $1 WHERE id = $2 RETURNING balance"
	} else {
		query = "UPDATE accounts SET balance = balance - $1 WHERE id = $2 RETURNING balance"
	}

	var newBalance int32
	tx_exec_err := tx.QueryRow(
		r.Context(),
		query,
		value, accountID,
	).Scan(&newBalance)

	UpdateSnapshot(r.Context(), tx, accountID, util.AccountSnapshot{
		CurrentBalance: newBalance,
		AsOf:           time.Now(),
	})

	if tx_exec_err != nil {
		http.Error(w, fmt.Sprintf("failed to update account: %v", tx_exec_err), http.StatusInternalServerError)
		return
	}
}

func UpdateSnapshot(ctx context.Context, tx pgx.Tx, accountID string, snapshot util.AccountSnapshot) error {
	snapshotJSON, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("failed to marshal snapshot: %v", err)
	}

	_, tx_exec_err := tx.Exec(ctx, "UPDATE accounts SET snapshot = snapshot || $2::jsonb WHERE id = $1", accountID, snapshotJSON)
	if tx_exec_err != nil {
		return fmt.Errorf("failed to update account: %v", tx_exec_err)
	}

	return nil
}

type CreateAccountRequest struct {
	Name     string `json:"name"`
	Currency string `json:"currency"`
	Balance  int32  `json:"balance"`
	// Metadata
}
