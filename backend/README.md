# Portfolio Backend API

This is the backend API for the portfolio project, built using Go and the Gin web framework. It provides RESTful endpoints to serve data to the frontend, including work experience, GitHub statistics, guestbook entries, and contact form submissions.

## Tech Stack

- **Language:** Go (Golang)
- **Web Framework:** [Gin](https://gin-gonic.com/)
- **ORM:** [GORM](https://gorm.io/)
- **Database:** PostgreSQL
- **Environment Management:** [godotenv](https://github.com/joho/godotenv)
- **CORS:** `gin-contrib/cors`

## Project Structure

```text
backend/
├── cmd/
│   └── api/
│       └── main.go       # Entry point of the application
├── internal/
│   ├── config/           # Database and environment configurations
│   ├── controllers/      # API route handlers (logic for each endpoint)
│   ├── models/           # GORM database models (Experience, GuestbookEntry, etc.)
│   ├── repository/       # Database connection and queries
│   └── routes/           # API route definitions and middleware setup
├── scripts/
│   └── seed_real.go      # Script to seed the database with initial template data
├── .env                  # Environment variables (not tracked in git)
├── go.mod                # Go module dependencies
└── go.sum                # Go module checksums
```

## API Endpoints

The API is prefixed with `/api/v1`.

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check to verify the API is running. |
| GET | `/experiences` | Retrieves the list of work/internship experiences for the timeline. |
| GET | `/github/stats` | Fetches GitHub statistics. |
| POST | `/contact` | Submits a contact form message. |
| GET | `/guestbook` | Retrieves all guestbook entries. |
| POST | `/guestbook` | Creates a new guestbook entry (can be anonymous). |

## Setup and Running Locally

1. **Database Setup**
   Ensure PostgreSQL is installed and running. Create a database named `portfolio`.
   
2. **Environment Variables**
   Create a `.env` file in the `backend/` directory with your database credentials. (You can copy from a `.env.example` if available, or define variables like `DB_HOST`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_PORT`).

3. **Install Dependencies**
   ```bash
   go mod download
   ```

4. **Run the Application**
   ```bash
   go run cmd/api/main.go
   ```
   The API will start and normally listen on port `8080`.

5. **Seed the Database (Optional)**
   You can populate the database with placeholder data by running the seed script:
   ```bash
   go run scripts/seed_real.go
   ```
