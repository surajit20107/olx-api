package httpx

import (
	"encoding/json"
	"net/http"
)

type errorCode string

type ErrorCode struct {
	value errorCode
}

var (
	CodeInvalidID        = ErrorCode{errorCode("invalid_id")}
	CodeInternalError    = ErrorCode{errorCode("internal_error")}
	CodeBadRequest       = ErrorCode{errorCode("bad_request")}
	CodeNotFound         = ErrorCode{errorCode("not_found")}
	CodeMalformedJSON    = ErrorCode{errorCode("malformed_json")}
	CodeValidationFailed = ErrorCode{errorCode("validation_failed")}
	CodeUnauthorized     = ErrorCode{errorCode("unauthorized")}
	CodeForbidden        = ErrorCode{errorCode("forbidden")}
	CodeConflict         = ErrorCode{errorCode("conflict")}
	CodeRateLimited      = ErrorCode{errorCode("rate_limited")}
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
	Field   string `json:"field,omitempty"`
}

func Error(w http.ResponseWriter, statusCode int, message string, code ErrorCode) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_ = json.NewEncoder(w).Encode(errorEnvelop{
		Error: errorPayload{
			Message: message,
			Code:    string(code.value),
		},
	})
}

func ValidationError(w http.ResponseWriter, statusCode int, message string, code ErrorCode, field string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_ = json.NewEncoder(w).Encode(errorEnvelop{
		Error: errorPayload{
			Message: message,
			Code:    string(code.value),
		},
	})
}
