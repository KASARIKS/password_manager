package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/kasariks/password_manager/internal/marshalerrors_json"
)

type greetings struct {
	Message string `json:"message"`
}

func MainHandler(w http.ResponseWriter, r *http.Request) {
	greetings := greetings{
		Message: "Hello world!",
	}
	res, err := json.Marshal(greetings)
	if err != nil {
		w.Write(marshalerrors_json.ErrorGreetingsJson(err))
		return
	}
	w.Write(res)
}
