// Package response provides a consistent envelope for all HTTP responses.
package response

import (
	"encoding/json"
	"net/http"
)

type Envelope struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
	Errors  []FieldErr  `json:"errors,omitempty"`
}

type Meta struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

type FieldErr struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

func JSON(w http.ResponseWriter, status int, env Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(env)
}

func OK(w http.ResponseWriter, msg string, data interface{}) {
	JSON(w, http.StatusOK, Envelope{Success: true, Message: msg, Data: data})
}

func OKList(w http.ResponseWriter, msg string, data interface{}, meta *Meta) {
	JSON(w, http.StatusOK, Envelope{Success: true, Message: msg, Data: data, Meta: meta})
}

func Created(w http.ResponseWriter, msg string, data interface{}) {
	JSON(w, http.StatusCreated, Envelope{Success: true, Message: msg, Data: data})
}

func Error(w http.ResponseWriter, status int, msg string, errs ...FieldErr) {
	JSON(w, status, Envelope{Success: false, Message: msg, Errors: errs})
}
