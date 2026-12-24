package main

import (
	"log"
	"os"

	"final-sprint/pkg/db"
	"final-sprint/pkg/server"
)

const (
	defaultPort   = "7540"
	defaultDBFile = "scheduler.db"
	defaultSecret = "final-sprint-jwt-secret"
)

func main() {
	dbFile := envOr("TODO_DBFILE", defaultDBFile)
	port := envOr("TODO_PORT", defaultPort)
	password := os.Getenv("TODO_PASSWORD")
	secret := envOr("TODO_JWT_SECRET", defaultSecret)

	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := server.StartServer(port, password, secret); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
