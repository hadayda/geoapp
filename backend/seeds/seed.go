package main

import (
	"context"
	"log"

	"geoapp/backend/db"
	"geoapp/backend/models"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Connect to database
	if err := db.Connect(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	// Create users
	users := []models.User{
		{
			ID:    uuid.New(),
			Name:  "John Doe",
			Email: "john.doe@example.com",
		},
		{
			ID:    uuid.New(),
			Name:  "Jane Smith",
			Email: "jane.smith@example.com",
		},
		{
			ID:    uuid.New(),
			Name:  "Bob Johnson",
			Email: "bob.johnson@example.com",
		},
		{
			ID:    uuid.New(),
			Name:  "Alice Williams",
			Email: "alice.williams@example.com",
		},
		{
			ID:    uuid.New(),
			Name:  "Charlie Brown",
			Email: "charlie.brown@example.com",
		},
	}

	for _, user := range users {
		_, err := db.DB.NewInsert().Model(&user).Exec(ctx)
		if err != nil {
			log.Printf("Failed to insert user %s: %v", user.Name, err)
			continue
		}
		log.Printf("✅ Created user: %s", user.Name)
	}

	// Create addresses
	addresses := []models.Address{
		{UserID: users[0].ID, City: "New York", Country: "USA"},
		{UserID: users[0].ID, City: "Los Angeles", Country: "USA"},
		{UserID: users[1].ID, City: "London", Country: "UK"},
		{UserID: users[1].ID, City: "Manchester", Country: "UK"},
		{UserID: users[1].ID, City: "Birmingham", Country: "UK"},
		{UserID: users[2].ID, City: "Toronto", Country: "Canada"},
		{UserID: users[3].ID, City: "Sydney", Country: "Australia"},
		{UserID: users[3].ID, City: "Melbourne", Country: "Australia"},
		{UserID: users[4].ID, City: "Paris", Country: "France"},
		{UserID: users[4].ID, City: "Lyon", Country: "France"},
		{UserID: users[4].ID, City: "Marseille", Country: "France"},
	}

	for _, address := range addresses {
		_, err := db.DB.NewInsert().Model(&address).Exec(ctx)
		if err != nil {
			log.Printf("Failed to insert address %s, %s: %v", address.City, address.Country, err)
			continue
		}
		log.Printf("✅ Created address: %s, %s", address.City, address.Country)
	}

	log.Println("🎉 Seeding completed successfully!")
}
