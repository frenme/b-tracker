package handler

import (
	"encoding/json"
	"net/http"
)

type SuccessResponse struct {
	Data    interface{} `json:"data"`
	Message string      `json:"message,omitempty"`
}

func WriteSuccessResponse(w http.ResponseWriter, statusCode int, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := SuccessResponse{
		Data:    data,
		Message: message,
	}
	json.NewEncoder(w).Encode(response)
}