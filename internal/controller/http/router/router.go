// Package router wires the HTTP routes of the wallet API.
package router

import (
	"net/http"

	"github.com/pinedadaniel/wallet-service/internal/controller/http/handler"
)

// Handlers groups the handlers exposed by the API.
type Handlers struct {
	Accounts  *handler.AccountHandler
	Transfers *handler.TransferHandler
}

// New returns the API router. It relies on the method and wildcard
// patterns introduced in Go 1.22, so no third-party router is needed.
func New(h Handlers) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /accounts", h.Accounts.Create)
	mux.HandleFunc("GET /accounts/{id}", h.Accounts.Get)
	mux.HandleFunc("POST /transfers", h.Transfers.Create)
	mux.HandleFunc("/", handler.NotFound)

	return mux
}
