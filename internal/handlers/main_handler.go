package handlers

import (
	"encoding/json"
	"net/http"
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
		http.Error(w, "error with greetings", http.StatusInternalServerError)
		return
	}
	w.Write(res)
}
