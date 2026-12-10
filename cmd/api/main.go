// Command api runs the wallet HTTP service on port 8080.
package main

import (
	"log"

	"github.com/pinedadaniel/wallet-service/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
