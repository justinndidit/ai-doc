package util

import (
	"encoding/json"
	"net/http"
)

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func RespondError(w http.ResponseWriter, status int, message string, err string) {
	respData := map[string]interface{}{
		"status":  "error",
		"message": message,
		"error":   err,
	}
	respondJSON(w, status, respData)
}

func RespondSuccess(w http.ResponseWriter, status int, message string, data interface{}) {
	respData := map[string]interface{}{
		"status":  "success",
		"message": message,
		"data":    data,
	}

	respondJSON(w, status, respData)
}
