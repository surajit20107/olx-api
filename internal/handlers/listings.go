package handlers

import "net/http"

func GetListingsHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("GetListingsHandler called"))
}
