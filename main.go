package main

import (
	"log"
	"net/http"
	"os"

	"final-go/pkg/api"
	"final-go/pkg/db"
)

const defaultPort = "7540"
const webDir = "./web"

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatalf("db init error: %v", err)
	}
	defer db.DB.Close()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}

	api.Init()
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Printf("starting server on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
