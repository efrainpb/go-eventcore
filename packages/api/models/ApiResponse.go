package models

import (
	"encoding/json"
	"net/http"
)

type (
	ErrorResponse struct {
		Code int         `json:"code"`
		Err  interface{} `json:"error"`
	}

	ApiResponse struct {
		Success bool        `json:"success"`
		Code    int         `json:"code"`
		Message string      `json:"message"`
		Data    interface{} `json:"data,omitempty"`
		Err     string      `json:"error,omitempty"`
	}

	Filters struct {
		StartDate string
		EndDate   string
	}
)

func EncodeResponse(w http.ResponseWriter, response interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

func EncodeError(w http.ResponseWriter, err interface{}, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(ErrorResponse{Code: code, Err: err})
}
