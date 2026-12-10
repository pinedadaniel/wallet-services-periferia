// Package app is the composition root: it wires dependencies and runs the
// HTTP server.
package app

import (
	"net/http"
	"time"

	"github.com/pinedadaniel/wallet-services-periferia/internal/controller/http/handler"
	"github.com/pinedadaniel/wallet-services-periferia/internal/controller/http/router"
	"github.com/pinedadaniel/wallet-services-periferia/internal/core/usecase/account"
	"github.com/pinedadaniel/wallet-services-periferia/internal/core/usecase/transfer"
	"github.com/pinedadaniel/wallet-services-periferia/internal/repository/memory"
	"github.com/pinedadaniel/wallet-services-periferia/pkg/idgen"
)

const Addr = ":8080" // fixed by the API contract

// NewHandler returns the API with fresh in-memory state; tests use it to
// exercise the exact production wiring.
func NewHandler() http.Handler {
	accounts := memory.NewAccountRepository()

	accountUseCase := account.New(accounts, idgen.NewSequence("acc"))
	transferUseCase := transfer.New(accounts, idgen.NewSequence("trf"), time.Now)

	return router.New(router.Handlers{
		Accounts:  handler.NewAccountHandler(accountUseCase),
		Transfers: handler.NewTransferHandler(transferUseCase),
	})
}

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
