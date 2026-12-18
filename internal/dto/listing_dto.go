package dto

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type CreateListingRequestDto struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	City        string `json:"city"`
}

type CreateListingResponsetDto struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}

type ListingResponseDto struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	City        string    `json:"city"`
	CreatedAt   time.Time `json:"created_at"`
}

type ListingsPageResponse struct {
	Data []ListingResponseDto `json:"data"`
	Meta PageMeta             `json:"meta"`
}

type PageMeta struct {
	Total   int  `json:"total"`
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	HasMore bool `json:"has_more"`
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	// returns formatted string as error
	// example.... "title": "must not be empty"
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// Validate request body before creating listing
func (req CreateListingRequestDto) CreateListingValidation() error {
	var fieldName string // currently validating field name
	var lengthCount int  // currently validating field length

	// Title validation
	fieldName = "title"
	var title string = strings.TrimSpace(req.Title)
	lengthCount = utf8.RuneCountInString(title)

	if title == "" {
		return &ValidationError{Field: fieldName, Message: "must not be empty"}
	}
	if lengthCount < 3 {
		return &ValidationError{Field: fieldName, Message: "must be atleast 3 characters long"}
	}
	if lengthCount > 120 {
		return &ValidationError{Field: fieldName, Message: "must not exceed 120 characters"}
	}

	// Description validation
	fieldName = "description"
	var description string = strings.TrimSpace(req.Description)
	lengthCount = utf8.RuneCountInString(description)

	if description == "" {
		return &ValidationError{Field: fieldName, Message: "must not be empty"}
	}
	if lengthCount < 10 {
		return &ValidationError{Field: fieldName, Message: "must be at least 10 characters long"}
	}
	if lengthCount > 1000 {
		return &ValidationError{Field: fieldName, Message: "must not exceed 1000 characters"}
	}

	// Price validation
	if req.Price <= 0 {
		return &ValidationError{Field: "price", Message: "must not be zero or negative"}
	}

	// City validation
	fieldName = "city"
	var city string = strings.TrimSpace(req.City)
	lengthCount = utf8.RuneCountInString(city)

	if city == "" {
		return &ValidationError{Field: fieldName, Message: "must not be empty"}
	}
	if lengthCount < 2 {
		return &ValidationError{Field: "city", Message: "must be at least 2 characters long"}
	}
	if lengthCount > 100 {
		return &ValidationError{Field: "city", Message: "must not exceed 100 characters"}
	}

	return nil
}
