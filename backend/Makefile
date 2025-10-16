.PHONY: run migrate-up migrate-down seed

run:
	go run main.go

migrate-up:
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5499/geoapp?sslmode=disable" up

migrate-down:
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5499/geoapp?sslmode=disable" down

seed:
	go run seeds/seed.go

