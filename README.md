# GeoApp

A full-stack application with a Go backend and React frontend for managing users and their addresses.

## 🏗️ Project Structure

```
geoapp/
├── backend/                 # Go backend
│   ├── controllers/        # API controllers
│   ├── db/                 # Database connection
│   ├── migrations/         # Database migrations
│   ├── models/             # Data models
│   ├── routes/             # Route definitions
│   ├── seeds/              # Seed data
│   ├── main.go            # Main entry point
│   ├── go.mod             # Go dependencies
│   ├── Dockerfile         # Backend Docker config
│   └── Makefile           # Backend commands
├── frontend/               # React frontend
│   ├── src/
│   │   ├── components/    # React components
│   │   ├── pages/         # Page components
│   │   ├── services/      # API services
│   │   ├── types/         # TypeScript types
│   │   ├── App.tsx        # Main App component
│   │   └── main.tsx       # Entry point
│   ├── package.json       # Frontend dependencies
│   └── vite.config.ts     # Vite configuration
└── docker-compose.yml     # Docker orchestration
```

## 🚀 Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)
- Node.js 18+ (for local development)
- golang-migrate CLI (for migrations)

### Install golang-migrate

**macOS:**
```bash
brew install golang-migrate
```

**Linux:**
```bash
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.16.2/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/
```

**Windows:**
Download from [golang-migrate releases](https://github.com/golang-migrate/migrate/releases)

## 🐳 Running with Docker Compose (Recommended)

1. **Start all services (PostgreSQL + Backend):**
   ```bash
   docker-compose up -d
   ```

2. **Run database migrations:**
   ```bash
   # Wait a few seconds for postgres to be ready, then run:
   cd backend
   make migrate-up
   ```

3. **Seed the database:**
   ```bash
   make seed
   ```

4. **Start the frontend (in a new terminal):**
   ```bash
   cd frontend
   npm install
   npm run dev
   ```

5. **Access the application:**
   - Frontend: http://localhost:5173
   - Backend API: http://localhost:8080

## 💻 Running Locally (Without Docker)

### Backend Setup

1. **Start PostgreSQL:**
   ```bash
   # Using Docker
   docker run --name geoapp-postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=geoapp -p 5432:5432 -d postgres:15-alpine
   ```

2. **Configure environment:**
   ```bash
   cd backend
   # The .env file is already created with default values
   ```

3. **Run migrations:**
   ```bash
   make migrate-up
   ```

4. **Seed the database:**
   ```bash
   make seed
   ```

5. **Start the backend:**
   ```bash
   make run
   ```

### Frontend Setup

1. **Install dependencies:**
   ```bash
   cd frontend
   npm install
   ```

2. **Start the development server:**
   ```bash
   npm run dev
   ```

## 📝 Available Commands

### Backend (Makefile)

```bash
make run            # Start the backend server
make migrate-up     # Run database migrations
make migrate-down   # Rollback migrations
make seed           # Seed the database with sample data
```

### Frontend (npm)

```bash
npm run dev         # Start development server
npm run build       # Build for production
npm run preview     # Preview production build
```

## 🔌 API Endpoints

- `GET /users` - List all users with their addresses
- `GET /users/{id}` - Get a specific user with addresses
- `GET /addresses` - List all addresses with user information

## 📊 Database Schema

### Users Table
- `id` (UUID, Primary Key)
- `name` (VARCHAR)
- `email` (VARCHAR)
- `created_at` (TIMESTAMP)

### Addresses Table
- `id` (UUID, Primary Key)
- `user_id` (UUID, Foreign Key → users.id)
- `city` (VARCHAR)
- `country` (VARCHAR)
- `created_at` (TIMESTAMP)

**Relationship:** One User has many Addresses (1:N)

## 🎨 Frontend Features

- **Users Tab:** View all users in a table with click-to-navigate
- **Addresses Tab:** View all addresses with associated user information
- **User Detail Page:** View detailed user information and their addresses
- Modern UI with Tailwind CSS
- TypeScript for type safety
- React Router for navigation

## 🛠️ Tech Stack

### Backend
- **Language:** Go 1.21
- **Framework:** net/http with gorilla/mux
- **ORM:** Bun (PostgreSQL)
- **Migrations:** golang-migrate
- **Database:** PostgreSQL 15

### Frontend
- **Framework:** React 18
- **Language:** TypeScript
- **Build Tool:** Vite
- **Styling:** Tailwind CSS
- **Routing:** React Router v6

### DevOps
- **Containerization:** Docker
- **Orchestration:** Docker Compose

## 🧪 Sample Data

After running `make seed`, the database will be populated with:
- 5 sample users (John Doe, Jane Smith, Bob Johnson, Alice Williams, Charlie Brown)
- 11 sample addresses across various cities and countries

## 📦 Environment Variables

Backend (`.env`):
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=geoapp
DB_SSLMODE=disable
SERVER_PORT=8080
```

## 🔧 Troubleshooting

### Backend can't connect to database
- Ensure PostgreSQL is running: `docker ps`
- Check connection settings in `.env`
- Wait a few seconds after starting postgres before running migrations

### Frontend can't reach backend
- Ensure backend is running on port 8080
- Check CORS settings in `backend/main.go`
- Verify API_BASE_URL in `frontend/src/services/api.ts`

### Migrations fail
- Ensure postgres is fully started (wait 5-10 seconds)
- Check if migrations already ran: `migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/geoapp?sslmode=disable" version`
- To reset: `make migrate-down` then `make migrate-up`

## 📄 License

MIT

