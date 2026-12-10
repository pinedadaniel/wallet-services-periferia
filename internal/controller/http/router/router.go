package router

import (
	"net/http"

	"github.com/pinedadaniel/wallet-services-periferia/internal/controller/http/handler"
)

type Handlers struct {
	Accounts  *handler.AccountHandler
	Transfers *handler.TransferHandler
}

// New uses the method and wildcard patterns of Go 1.22's ServeMux, so no
// third-party router is needed.
//
// The "/" catch-all keeps every 404 in JSON, but it also hides the mux's
// built-in 405. Each route therefore registers a method-less twin, which
// only matches when the method-specific pattern does not.
func New(h Handlers) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /accounts", h.Accounts.Create)
	mux.HandleFunc("/accounts", handler.MethodNotAllowed(http.MethodPost))

	mux.HandleFunc("GET /accounts/{id}", h.Accounts.Get)
	mux.HandleFunc("/accounts/{id}", handler.MethodNotAllowed(http.MethodGet, http.MethodHead))

	mux.HandleFunc("POST /transfers", h.Transfers.Create)
	mux.HandleFunc("/transfers", handler.MethodNotAllowed(http.MethodPost))

	mux.HandleFunc("/", handler.NotFound)

	return mux
}
