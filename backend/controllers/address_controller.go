package controllers

import (
	"context"
	"encoding/json"
	"net/http"

	"geoapp/backend/db"
	"geoapp/backend/models"
)

func GetAddresses(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	var addresses []models.Address

	err := db.DB.NewSelect().
		Model(&addresses).
		Relation("User").
		Scan(ctx)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(addresses)
}
