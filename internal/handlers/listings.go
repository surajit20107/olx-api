package handlers

import (
	"database/sql"
	"net/http"
)

func GetListingsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("GetListingsHandler called"))
	}
}
