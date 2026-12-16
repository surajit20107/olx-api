package httpx

import (
	"encoding/json"
	"net/http"
)

const (
	CodeInvalidID        string = "invalid_id"
	CodeInternalError    string = "internal_error"
	CodeNotFound         string = "not_found"
	CodeMalformedJSON    string = "malformed_json"
	CodeValidationFailed string = "validation_failed"
	CodeUnauthorized     string = "unauthorized"
	CodeForbidden        string = "forbidden"
	CodeConflict         string = "conflict"
	CodeRateLimited      string = "rate_limited"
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
			Message: message,
			Code:    customCode,
		},
	})
}
