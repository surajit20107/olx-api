package httpx

import (
	"encoding/json"
	"net/http"
)

/**
Error Envelop:
{
	"error": {
		"code": "not_found",
		"message": "Record not found"
	}
}
**/

type errorEnvelop struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func Error(w http.ResponseWriter, statusCode int, message string, customCode string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(errorEnvelop{
		Error: errorPayload{
			Code: customCode,
			Message: message,
		},
	})
}
