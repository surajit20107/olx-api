package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/surajit20107/olx-api/internal/dto"
	"github.com/surajit20107/olx-api/internal/httpx"
	"github.com/surajit20107/olx-api/internal/middleware"
)

type ListingsHandler struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewListingsHandler(db *sql.DB, logger *slog.Logger) *ListingsHandler {
	return &ListingsHandler{
		db:     db,
		logger: logger,
	}
}

// fetch listings from db
func (lh ListingsHandler) List(w http.ResponseWriter, r *http.Request) {
	// request scoped context
	ctx := r.Context()
	requestId := middleware.GetRequestIdFromContext(ctx)

	rows, err := lh.db.QueryContext(ctx,
		`SELECT id, title, description, price, city, created_at
			FROM listings
			ORDER BY created_at DESC
			LIMIT 50`)

	if err != nil {
		lh.logger.Error("Error fetching listings", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.CodeInternalError)
		return
	}

	defer rows.Close()

	// Initialize a slice to hold the listings
	listings := []dto.ListingResponseDto{}

	// Iterate over the rows and scan each row into a listing struct
	for rows.Next() {
		var l dto.ListingResponseDto

		// Scan the row into the listing struct
		if err := rows.Scan(&l.ID, &l.Title, &l.Description, &l.Price, &l.City, &l.CreatedAt); err != nil {
			lh.logger.Error("Error scanning row", "request_id", requestId, "error", err)
			httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.CodeInternalError)
			return
		}

		//  Append the listing to the slice
		listings = append(listings, l)
	}

	// Check for any errors that occurred during iteration
	if err := rows.Err(); err != nil {
		lh.logger.Error("Error iterating rows", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.CodeInternalError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(listings)
}

// delete a listing from db
func (lh ListingsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// request scoped context
	ctx := r.Context()
	requestId := middleware.GetRequestIdFromContext(ctx)

	// Get the listing ID from the URL path
	id := r.PathValue("id")

	if _, err := uuid.Parse(id); err != nil {
		lh.logger.Error("invalid listing id", "listing_id", id, "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusBadRequest, "Invalid listing ID", httpx.CodeBadRequest)
		return
	}

	_, err := lh.db.ExecContext(ctx, `DELETE FROM listings WHERE id = $1`, id)

	if err != nil {
		lh.logger.Error("Error deleting listing", "listing_id", id, "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.CodeInternalError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// create a new listing
func (lh ListingsHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middleware.GetRequestIdFromContext(ctx)

	var reqBody dto.CreateListingRequestDto
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		lh.logger.Error("Error parsing request body", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusBadRequest, "invalid request", httpx.CodeMalformedJSON)
		return
	}

	reqBody.Title = strings.TrimSpace(reqBody.Title)
	reqBody.Description = strings.TrimSpace(reqBody.Description)
	reqBody.City = strings.TrimSpace(reqBody.City)

	if err := reqBody.CreateListingValidation(); err != nil {
		var fields *dto.ValidationError
		errors.As(err, &fields)
		httpx.ValidationError(w, http.StatusBadRequest, err.Error(), httpx.CodeValidationFailed, fields.Field)
		return
	}

	row := lh.db.QueryRowContext(ctx, `
	INSERT INTO listings (title, description, price, city)
	VALUES ($1, $2, $3, $4) RETURNING id, title, created_at`,
	reqBody.Title, reqBody.Description, reqBody.Price, reqBody.City)

	var response dto.CreateListingResponsetDto

	if err := row.Scan(&response.ID, &response.Title, &response.CreatedAt); err != nil {
		lh.logger.Error("Error creating listing", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal server error", httpx.CodeInternalError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(response)
}
