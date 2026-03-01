# SnipTest - Text Snippet Shortener

A simple URL shortener for text snippets built with Go and [Fiber](https://gofiber.io/). Store and share text snippets using short codes.

## ⚡ Tech Stack

- **Go 1.24.5** - Programming language
- **Fiber v2** - Fast Express-inspired web framework
- **MongoDB** - Database for persistent storage with TTL support
- **In-memory storage** - Available as fallback option (see [internal/repo/memory.go](internal/repo/memory.go))

## 🚀 Quick Start

### Build and Run

```bash
# Build the application
go build -o sniptest main.go

# Run the server
./sniptest
```

The server will start on `http://localhost:3456`

### Using the API

#### Create a Snippet

```bash
curl -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d '{"text": "Hello, World!", "ttlSeconds": 0}'
```

Response:
```json
{
  "code": "aZ3kP9",
  "shortUrl": "http://localhost:3456/s/aZ3kP9"
}
```

#### View a Snippet

Open the short URL in your browser:
```
http://localhost:3456/s/aZ3kP9
```

Or use curl:
```bash
curl http://localhost:3456/s/aZ3kP9
```

#### Health Check

```bash
curl http://localhost:3456/healthz
```

## 📁 Project Structure

```
snipTest/
├── main.go                          # Entry point
├── internal/
│   ├── domain/                      # Domain entities & interfaces
│   │   ├── snip.go                  # Snip entity & DTOs
│   │   ├── errors.go                # Domain errors
│   │   └── repository.go            # Repository interface
│   ├── repo/                        # Repository implementations
│   │   └── memory.go                # In-memory repository
│   ├── usecase/                     # Business logic
│   │   └── snip.go                  # Snippet use cases
│   └── http/
│       └── handler/                 # HTTP handlers
│           └── snip.go              # Snippet handlers
├── go.mod
└── README.md
```

## 🎯 Features

- ✅ **Fast & Efficient** - Built with Fiber web framework
- ✅ **MongoDB Storage** - Persistent storage with automatic TTL
- ✅ Create text snippets with auto-generated short codes
- ✅ View snippets in a clean HTML interface
- ✅ Optional TTL (time-to-live) for snippets
- ✅ Text length validation (max 4000 characters)
- ✅ Collision handling with retry mechanism (3 attempts)
- ✅ Request logging middleware
- ✅ Auto-recovery from panics
- ✅ Default 3-day expiration for all snippets
- ✅ Configurable via environment variables

## ⚙️ Configuration

The application uses environment variables for configuration. You can set these before running:

```bash
# MongoDB connection (defaults shown)
export MONGO_URI="xxxxx"
export MONGO_DB_NAME="snaptest"
export MONGO_COLLECTION="snaps"

# Server settings
export SERVER_PORT=":3456"
export BASE_URL="http://localhost:3456"
```

**Default Values:**
- MongoDB URI: Connected to vdatabase cluster
- Database: `snaptest`
- Collection: `snaps`
- Default TTL: 3 days for all snippets
- Server Port: `:3456`

**Note:** All snippets automatically expire after 3 days unless a shorter TTL is specified via `ttlSeconds` in the request.

## ⚠️ Validation Rules

- **Text**: Required, must not be empty
- **Text Length**: Maximum 4000 characters
- **TTL**: Optional, `0` means no expiration

## 🧪 Example Usage

### Create a snippet with TTL (expires in 1 hour)

```bash
curl -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d '{"text": "This will expire in 1 hour", "ttlSeconds": 3600}'
```

### Create a permanent snippet

```bash
curl -X POST http://localhost:3456/api/v1/snips \
  -H "Content-Type: application/json" \
  -d '{"text": "This snippet never expires", "ttlSeconds": 0}'
```

## 📝 API Endpoints

| Method | Endpoint          | Description                    |
|--------|-------------------|--------------------------------|
| POST   | /api/v1/snips     | Create a new snippet           |
| GET    | /s/:code          | View snippet (HTML)            |
| GET    | /healthz          | Health check                   |

## 🔧 Development

### Prerequisites

- Go 1.24.5 or higher
- Fiber v2 (automatically installed via `go mod`)

### Install dependencies

```bash
go mod download
```

### Run without building

```bash
go run main.go
```

### Clean build

```bash
go clean
go build -o sniptest main.go
```

## 📖 Learning Path

This project is designed to be implemented step-by-step:

1. **Milestone 1** (Current - MVP):
   - In-memory storage
   - Basic CRUD operations
   - Simple HTML rendering

2. **Milestone 2** (Next):
   - MongoDB integration
   - Configuration management
   - Better error handling

3. **Future Enhancements**:
   - Syntax highlighting for code snippets
   - Custom short codes
   - Analytics/view counts
   - API authentication

## 🤝 Contributing

This is a learning project. Feel free to experiment and add features!

## 📄 License

MIT License - Use as you wish!
