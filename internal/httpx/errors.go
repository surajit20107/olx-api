package httpx

import (
	"encoding/json"
	"net/http"
)

type ErrorCode string

const (
	CodeInvalidID        ErrorCode = "invalid_id"
	CodeInternalError    ErrorCode = "internal_error"
	CodeNotFound         ErrorCode = "not_found"
	CodeMalformedJSON    ErrorCode = "malformed_json"
	CodeValidationFailed ErrorCode = "validation_failed"
	CodeUnauthorized     ErrorCode = "unauthorized"
	CodeForbidden        ErrorCode = "forbidden"
	CodeConflict         ErrorCode = "conflict"
	CodeRateLimited      ErrorCode = "rate_limited"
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
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

func Error(w http.ResponseWriter, statusCode int, message string, customCode ErrorCode) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(errorEnvelop{
		Error: errorPayload{
			Message: message,
			Code:    customCode,
		},
	})
}
