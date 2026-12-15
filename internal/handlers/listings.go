package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type listing struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       string    `json:"price"`
	City        string    `json:"city"`
	CreatedAt   time.Time `json:"created_at"`
}

type ListingsHandler struct {
	db *sql.DB
}

func NewListingsHandler(db *sql.DB) *ListingsHandler {
	return &ListingsHandler{
		db: db,
	}
}

// fetch listings from db
func (lh ListingsHandler) List(w http.ResponseWriter, r *http.Request) {
	// request scoped context
	ctx := r.Context()

	rows, err := lh.db.QueryContext(ctx,
		`SELECT id, title, description, price, city, created_at
			FROM listings
			ORDER BY created_at DESC
			LIMIT 50`)

	if err != nil {
		log.Printf("Error executing query: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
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
			log.Printf("Error scanning row: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		//  Append the listing to the slice
		listings = append(listings, l)
	}

	// Check for any errors that occurred during iteration
	if err := rows.Err(); err != nil {
		log.Printf("Error iterating over rows: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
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

	// Get the listing ID from the URL path
	id := r.PathValue("id")

	_, err := lh.db.ExecContext(ctx, `DELETE FROM listings WHERE id = $1`, id)
	if err != nil {
		log.Printf("Error deleting listing: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
