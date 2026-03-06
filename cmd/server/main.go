package main

import (
	"log"
	"os"

	"github.com/Kohaku233/kohaku_backend_go/internal/app"
)

func main() {
	if err := app.Run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
