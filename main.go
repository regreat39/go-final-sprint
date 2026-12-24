package main

import (
	"final-sprint/pkg/db"
	"final-sprint/pkg/server"
	"log"
	"os"
)

const defaultPort = "7540"

func main() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}
	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}

	if err := server.StartServer(port); err != nil {
		log.Fatal(err)
	}
}
