package main

import (
	"log"
	"net/http"

	"github.com/kasariks/password_manager/internal/server"
)

func main() {
	router, err := server.CreateServer(nil)
	if err != nil {
		log.Fatalf("Error with creating the server: %s\n", err.Error())
	}

	if err := http.ListenAndServe(router.Server.Addr, router.Server.Handler); err != nil {
		log.Fatalf("Error with starting the server: %s\n", err.Error())
	}
}
