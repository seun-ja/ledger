package transactions

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"ledger/cmd/accounts"
	"ledger/cmd/type_sense"
	"ledger/cmd/util"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oklog/ulid/v2"
)

func InitiateTransaction(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, typeSenseClient type_sense.TypeSenseClient) {
	util.Authenticate(w, r)
	var initiate_transaction_request InitiateTransactionRequest

	if err := json.NewDecoder(r.Body).Decode(&initiate_transaction_request); err != nil {
		http.Error(w, util.ExpectedInitiateTransactionRequestRequestData().Message, util.ExpectedInitiateTransactionRequestRequestData().Code)
		return
	}

	// get current new_balance of account
	new_balance, err := computeBalance(getCurrentAccountBalance(initiate_transaction_request.AccountID, r.Context(), pool), initiate_transaction_request.Amount, initiate_transaction_request.Direction)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	tx, tx_begin_err := pool.Begin(r.Context())
	if tx_begin_err != nil {
		http.Error(w, tx_begin_err.Error(), http.StatusInternalServerError)
		return
	}

	defer tx.Rollback(r.Context())

	t := time.Now()
	entropy := ulid.Monotonic(rand.New(rand.NewSource(t.UnixNano())), 0)
	referenceID := ulid.MustNew(ulid.Timestamp(t), entropy).String()

	//TODO: added error handler checking invalid account id
	_, transaction_tx_exec_err := tx.Exec(r.Context(), "INSERT into transactions (reference_id, amount, account_id, direction) values ($1, $2, $3, $4)", referenceID, initiate_transaction_request.Amount, initiate_transaction_request.AccountID, initiate_transaction_request.Direction)
	if transaction_tx_exec_err != nil {
		http.Error(w, fmt.Sprintf("failed to insert account: %v", transaction_tx_exec_err), http.StatusInternalServerError)
		return
	}

	accounts.UpdateAccount(w, r, tx, initiate_transaction_request.AccountID, new_balance, initiate_transaction_request.Direction)

	tx.Commit(r.Context())
	w.WriteHeader(http.StatusOK)

	type_sense_err := typeSenseClient.Upsert("accounts", util.TransactionSearchDocument{
		Id:        referenceID,
		AccountID: initiate_transaction_request.AccountID,
	})

	if type_sense_err != nil {
		log.Printf("failed to upsert TypeSense: %v", type_sense_err)
	}

	// compute transaction in database
	json.NewEncoder(w).Encode(fmt.Sprintf("Transaction initiated successfully. ReferenceID: %v", referenceID))
}

func getCurrentAccountBalance(accountID string, ctx context.Context, pool *pgxpool.Pool) int32 {
	var balance int32
	err := pool.QueryRow(ctx, "SELECT balance FROM ACCOUNT WHERE id = $1", accountID).Scan(&balance)
	if err != nil {
		return 0
	}
	return balance
}

func computeBalance(currentBalance int32, amount int32, Direction string) (int32, error) {
	switch Direction {
	case "debit":
		if currentBalance-amount < 0 {
			return 0, fmt.Errorf("insufficient balance")
		}
		return currentBalance - amount, nil
	case "credit":
		return currentBalance + amount, nil
	}

	return 0, fmt.Errorf("invalid transaction type")
}

type InitiateTransactionRequest struct {
	Amount    int32  `json:"amount"`
	AccountID string `json:"account_id"`
	Direction string `json:"direction"`
}
