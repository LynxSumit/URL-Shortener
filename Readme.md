# URL Shortener (Clipr)

A simple and efficient URL shortening service built with **Go**, **PostgreSQL**, and **REST API**.

## Features

✨ **Core Features:**
- Shorten long URLs into compact, shareable links
- Instant redirection to original URLs
- 6-character alphanumeric codes for easy sharing
- PostgreSQL database for persistent storage
- RESTful API endpoints
- Environment-based configuration
- Hot-reload development with Air

## Tech Stack

- **Language:** Go 1.26+
- **Database:** PostgreSQL (Neon)
- **Framework:** Standard library `net/http`
- **Package Manager:** Go Modules
- **Development Tool:** Air (hot-reload)

## Prerequisites

- Go 1.26 or higher
- PostgreSQL database (local or managed like Neon)
- `air` for development (optional but recommended)

## Installation

1. **Clone the repository:**
```bash
git clone https://github.com/LynxSumit/URL-Shortener.git
cd URL-Shortener
```

2. **Install dependencies:**
```bash
go mod download
```

3. **Install Air (optional, for hot-reload):**
```bash
go install github.com/air-verse/air@latest
```

## Configuration

### Environment Variables

Create a `.env` file in the project root:

```env
NEON_DB_URL=postgres://username:password@host:5432/dbname?sslmode=require
```

Get your Neon database URL from [console.neon.tech](https://console.neon.tech)

### Database Setup

Create the `urls` table in your PostgreSQL database:

```sql
CREATE TABLE urls (
  id SERIAL PRIMARY KEY,
  code VARCHAR(10) UNIQUE NOT NULL,
  original_url TEXT NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Running the Project

### Development (with hot-reload)
```bash
/Users/su/go/bin/air
```

The server will start on `http://localhost:3000` and automatically restart when you save changes.

### Production (standard)
```bash
go run main.go
```

## API Endpoints

### 1. Shorten a URL
**POST** `/api/v1/urls`

**Request:**
```bash
curl -X POST http://localhost:3000/api/v1/urls \
  -H "Content-Type: application/json" \
  -d '{"long_url":"https://www.example.com/very/long/path"}'
```

**Response:**
```json
{
  "short_url": "http://localhost:3000/abc123",
  "message": "Clipped successfully"
}
```

### 2. Redirect to Original URL
**GET** `/:code`

**Request:**
```bash
curl -L http://localhost:3000/abc123
```

**Response:**
- HTTP 302 redirect to the original URL
- HTTP 404 if code not found

## Project Structure

```
URL-Shortener/
├── main.go                 # Entry point & HTTP server setup
├── handler/
│   └── url_handler.go     # HTTP request handlers
├── service/
│   └── url_service.go     # Business logic
├── repository/
│   ├── db.go              # Database connection
│   └── url_repository.go  # Data access layer
├── utils/
│   └── util.go            # Helper functions
├── go.mod                 # Module definition
├── .env                   # Environment variables (not committed)
├── .gitignore            # Git ignore rules
└── Readme.md             # This file
```

## Development Workflow

1. **Make code changes** to any `.go` file
2. **Air automatically detects changes** and rebuilds
3. **Server restarts** with new code
4. **No manual restart needed!**

### Example: Add error logging
Edit any file → Save → Air rebuilds and restarts → Test new changes immediately

## Error Handling

The application now includes proper error handling:
- Invalid URLs return `400 Bad Request` with error message
- Non-existent codes return `404 Not Found`
- Database errors are logged and reported gracefully
- No panic crashes—all errors are handled safely

## Testing

Test the endpoints using `curl`:

```bash
# Create short URL
SHORT=$(curl -s -X POST http://localhost:3000/api/v1/urls \
  -H "Content-Type: application/json" \
  -d '{"long_url":"https://github.com"}' | jq -r '.short_url')

echo "Short URL: $SHORT"

# Test redirect
curl -I "$SHORT"
```

## Future Improvements

- 🔒 Authentication & authorization
- 📊 Analytics (click tracking, stats)
- ⏰ Expiration dates for URLs
- 🎨 Custom short codes
- 🔐 Link password protection
- 📱 QR code generation
- 🛑 Rate limiting & abuse protection

## Troubleshooting

**Port 3000 already in use:**
```bash
lsof -i :3000 | grep LISTEN | awk '{print $2}' | xargs kill -9
```

**Database connection error:**
- Check `.env` file has correct `NEON_DB_URL`
- Verify PostgreSQL is running
- Test connection with: `psql <connection-string>`

**Air not found:**
```bash
go install github.com/air-verse/air@latest
export PATH=$PATH:$(go env GOPATH)/bin
```

## License

MIT License - Feel free to use this project for learning and development.

## Author

Sumit Upadhyay (@LynxSumit)

---

**Happy URL shortening!** 🚀
