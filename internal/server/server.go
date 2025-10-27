package server

import (
	"log"
	"net/http"
	"time"

	"github.com/kasariks/password_manager/internal/handlers"
)

var httpPort = ":8080"

type routerData struct {
	Logger *log.Logger
	Server *http.Server
}

func CreateServer(logger *log.Logger) (*routerData, error) {
	initHandlers()
	router := newRouterData(logger)
	return router, nil
}

func initHandlers() {
	http.HandleFunc("/", handlers.MainHandler)
}

func newRouterData(logger *log.Logger) *routerData {
	server := &http.Server{
		Addr:         httpPort,
		Handler:      http.DefaultServeMux,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		IdleTimeout:  time.Second * 5,
	}

	router := &routerData{
		Logger: logger,
		Server: server,
	}

	return router
}
