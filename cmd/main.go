package main

import (
	"log"
	"os"

	"go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)

	srv := server.NewServer(logger)

	err := srv.HTTP.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
