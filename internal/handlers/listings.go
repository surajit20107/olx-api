package handlers

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/surajit20107/olx-api/internal/httpx"
	"github.com/surajit20107/olx-api/internal/middleware"
)

type listing struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	City        string    `json:"city"`
	CreatedAt   time.Time `json:"created_at"`
}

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
	listings := []listing{}

	// Iterate over the rows and scan each row into a listing struct
	for rows.Next() {
		var l listing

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

	_, err := lh.db.ExecContext(ctx, `DELETE FROM listings WHERE id = $1`, id)

	if err != nil {
		lh.logger.Error("Error deleting listing", "listing_id", id, "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.CodeInternalError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (lh ListingsHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middleware.GetRequestIdFromContext(ctx)

	var reqBody listing
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		lh.logger.Error("Error parsing request body", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusBadRequest, "invalid request", httpx.CodeMalformedJSON)
		return
	}

	row := lh.db.QueryRowContext(ctx, `
	INSERT INTO listings (title, description, price, city)
	VALUES ($1, $2, $3, $4) RETURNING id`,
	reqBody.Title, reqBody.Description, reqBody.Price, reqBody.City)

	var createdListingID string

	if err := row.Scan(&createdListingID); err != nil {
		lh.logger.Error("Error creating listing", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal server error", httpx.CodeInternalError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"id": createdListingID,
	})
}
