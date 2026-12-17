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

	// Title validation
	fieldName = "title"
	var title string = strings.TrimSpace(req.Title)
	var count int = utf8.RuneCountInString(title)

	if title == "" {
		return &ValidationError{Field: fieldName, Message: "must not be empty"}
	}
	if count < 3 {
		return &ValidationError{Field: fieldName, Message: "must be atleast 3 characters long"}
	}
	if count > 120 {
		return &ValidationError{Field: fieldName, Message: "must not exceed 120 characters"}
	}

	// Description validation
	fieldName = "description"
	var description string = strings.TrimSpace(req.Description)

	if description == "" {
		return &ValidationError{Field: fieldName, Message: "must not be empty"}
	}
	if len(description) < 10 {
		return &ValidationError{Field: fieldName, Message: "must be at least 10 characters long"}
	}
	if len(description) > 1000 {
		return &ValidationError{Field: fieldName, Message: "must not exceed 1000 characters"}
	}

	// Price validation
	if req.Price <= 0 {
		return &ValidationError{Field: "price", Message: "must not be zero or negative"}
	}

	// City validation
	fieldName = "city"
	var city string = strings.TrimSpace(req.City)

	if city == "" {
		return &ValidationError{Field: fieldName, Message: "must not be empty"}
	}
	if len(city) < 2 {
		return &ValidationError{Field: "city", Message: "must be at least 2 characters long"}
	}
	if len(city) > 100 {
		return &ValidationError{Field: "city", Message: "must not exceed 100 characters"}
	}

	return nil
}
