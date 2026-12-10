// Package app is the composition root: it builds the dependency graph and
// runs the HTTP server.
package app

import (
	"net/http"
	"time"

	"github.com/pinedadaniel/wallet-service/internal/controller/http/handler"
	"github.com/pinedadaniel/wallet-service/internal/controller/http/router"
	"github.com/pinedadaniel/wallet-service/internal/core/usecase/account"
	"github.com/pinedadaniel/wallet-service/internal/core/usecase/transfer"
	"github.com/pinedadaniel/wallet-service/internal/repository/memory"
	"github.com/pinedadaniel/wallet-service/pkg/idgen"
)

// Addr is the address the service listens on, fixed by the API contract.
const Addr = ":8080"

// NewHandler wires every dependency and returns the API handler with fresh,
// empty in-memory state.
func NewHandler() http.Handler {
	accounts := memory.NewAccountRepository()

	accountUseCase := account.New(accounts, idgen.NewSequence("acc"))
	transferUseCase := transfer.New(accounts, idgen.NewSequence("trf"), time.Now)

	return router.New(router.Handlers{
		Accounts:  handler.NewAccountHandler(accountUseCase),
		Transfers: handler.NewTransferHandler(transferUseCase),
	})
}

// Run starts the HTTP server and blocks until it stops.
func Run() error {
	server := &http.Server{
		Addr:              Addr,
		Handler:           NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	return server.ListenAndServe()
}
