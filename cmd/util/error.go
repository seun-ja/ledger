package util

import "net/http"

type Error struct {
	Message string
	Code    int
}

func ExpectedAccountCreationRequestData(err error) Error {
	return Error{
		Message: "Expected request data: " + err.Error(),
		Code:    http.StatusBadRequest,
	}
}

func ExpectedInitiateTransactionRequestRequestData() Error {
	return Error{
		Message: "Expected transaction initialization data",
		Code:    http.StatusBadRequest,
	}
}
