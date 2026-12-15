package main

import (
	"log"

	"ticket-system/internal/bootstrap"
)

func main() {
	if err := bootstrap.RunCommand("notification", bootstrap.RunNotification); err != nil {
		log.Fatal(err)
	}
}
