package main

import (
	"log"

	"github.com/pinedadaniel/wallet-services-periferia/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
