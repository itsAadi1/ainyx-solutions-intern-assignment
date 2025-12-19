# Ainyx Solutions Intern Assignment

## Prerequisites

### Local Development
- Go 1.25.5 or higher
- PostgreSQL 15 or higher
- SQLC v1.30.0
- Migrate tool

### Docker
- Docker
- Docker Compose

## Setup and Run Instructions

### Running with Docker (Recommended)

1. **Start all services:**
   ```bash
   docker compose up --build
   ```

2. **Access the API:**
   - API: `http://localhost:3000`

The Docker setup includes:
- PostgreSQL database (port 5432)
- Database migrations (runs automatically)
- API server (port 3000)

**Useful Docker commands:**
```bash
# Run in background
docker compose up -d

# Stop and remove containers
docker compose down

# View logs
docker compose logs -f

```

### Running Locally

1. **Set up PostgreSQL database:**
   ```sql
   CREATE DATABASE userdb;
   CREATE USER appuser WITH PASSWORD 'app123';
   GRANT ALL PRIVILEGES ON DATABASE userdb TO appuser;
   ```

2. **Run database migrations:**
   ```bash
   migrate -path db/migrations -database "postgres://appuser:app123@localhost:5432/userdb?sslmode=disable" up
   ```

3. **Generate SQLC code:**
   ```bash
   cd db/sqlc
   sqlc generate
   cd ../..
   ```

4. **Install dependencies:**
   ```bash
   go mod download
   ```

5. **Set environment variables (optional - defaults are provided):**
   ```bash
   # Windows PowerShell
   $env:DB_HOST="localhost"
   $env:DB_PORT="5432"
   $env:DB_USER="appuser"
   $env:DB_PASSWORD="app123"
   $env:DB_NAME="userdb"
   $env:SERVER_PORT="3000"

   # Linux/Mac
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=appuser
   export DB_PASSWORD=app123
   export DB_NAME=userdb
   export SERVER_PORT=3000
   ```

6. **Run the application:**
   ```bash
   go run cmd/server/main.go
   ```

The server will start on `http://localhost:3000`.

## Environment Variables

| Variable | Default Value |
|----------|---------------|
| `SERVER_PORT` | `3000` |
| `SERVER_HOST` | `0.0.0.0` |
| `DB_HOST` | `localhost` |
| `DB_PORT` | `5432` |
| `DB_USER` | `appuser` |
| `DB_PASSWORD` | `app123` |
| `DB_NAME` | `userdb` |
| `DB_SSLMODE` | `disable` |
