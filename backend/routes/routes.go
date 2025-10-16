package routes

import (
	"geoapp/backend/controllers"

	"github.com/gorilla/mux"
)

func SetupRoutes() *mux.Router {
	router := mux.NewRouter()

	// User routes
	router.HandleFunc("/users", controllers.GetUsers).Methods("GET")
	router.HandleFunc("/users/{id}", controllers.NewGetUser).Methods("GET")

	// Address routes
	router.HandleFunc("/addresses", controllers.GetAddresses).Methods("GET")

	return router
}
