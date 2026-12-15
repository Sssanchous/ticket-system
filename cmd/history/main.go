package main

import (
	"log"

	"ticket-system/internal/bootstrap"
)

func main() {
	if err := bootstrap.RunCommand("history", bootstrap.RunHistory); err != nil {
		log.Fatal(err)
	}
}
