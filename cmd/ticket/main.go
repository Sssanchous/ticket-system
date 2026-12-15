package main

import (
	"log"

	"ticket-system/internal/bootstrap"
)

func main() {
	if err := bootstrap.RunCommand("ticket", bootstrap.RunTicket); err != nil {
		log.Fatal(err)
	}
}
