package controllers

import (
	"context"
	"encoding/json"
	"net/http"

	"geoapp/backend/db"
	"geoapp/backend/models"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func GetUsers(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	var users []models.User

	err := db.DB.NewSelect().
		Model(&users).
		Relation("Addresses").
		Scan(ctx)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func NewGetUser(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	params := mux.Vars(r)

	myUserID, err := uuid.Parse(params["id"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var myUser models.User
	err = db.DB.NewSelect().
		Model(&myUser).
		Where("id = ?", myUserID).
		Relation("Addresses").
		Scan(ctx)

	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(myUser)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	var myUser models.User

	err := json.NewDecoder(r.Body).Decode(&myUser)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	myUser.ID = uuid.New()

	_, err = db.DB.NewInsert().Model(&myUser).Exec(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(myUser)
}