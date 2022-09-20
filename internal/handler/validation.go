package handler

import (
	"encoding/json"
	"net/http"
	"strings"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func writeErrorResponse(w http.ResponseWriter, statusCode int, err string, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := ErrorResponse{
		Error:   err,
		Message: message,
	}
	json.NewEncoder(w).Encode(response)
}

func validateCreateHabitRequest(req *CreateHabitRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return &ValidationError{"name", "name is required"}
	}
	
	if len(req.Name) > 100 {
		return &ValidationError{"name", "name cannot exceed 100 characters"}
	}
	
	if len(req.Description) > 500 {
		return &ValidationError{"description", "description cannot exceed 500 characters"}
	}
	
	return nil
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}