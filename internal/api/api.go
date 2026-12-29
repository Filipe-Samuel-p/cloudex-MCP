// Package api concentra o tratamento de erros e as respostas HTTP.
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// Error é um erro que pode ser mostrado ao cliente
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

// ErrorResponse é o corpo JSON devolvido em caso de erro
type ErrorResponse struct {
	Error string `json:"error"`
}

// Handler é um handler HTTP que pode retornar erro
type Handler func(w http.ResponseWriter, r *http.Request) error

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := h(w, r)
	if err == nil {
		return
	}

	status, message := http.StatusInternalServerError, "erro interno"

	var apiErr *Error
	if errors.As(err, &apiErr) {
		status, message = apiErr.Status, apiErr.Message
	}

	log.Printf("%s %s -> %d: %v", r.Method, r.URL.Path, status, err)
	WriteJSON(w, status, ErrorResponse{Error: message})
}

func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("writing response: %v", err)
	}
}
