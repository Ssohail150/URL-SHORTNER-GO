# URL Shortener

A full-stack URL shortener built with **Go** and **MongoDB**. Paste a long URL, get a short link, track clicks — all served from a single Go binary with a clean web UI.

---

## Features

- Shorten any valid URL to a 6-character code
- Redirect short links to the original URL instantly
- Track click count per short URL
- Log every click with IP address and user agent
- View all recently created URLs in a table
- Toggle between dark and light theme
- Cryptographically secure random code generation

---

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go 1.21+ |
| Router | [chi](https://github.com/go-chi/chi) |
| Database | MongoDB |
| ODM Driver | [mongo-go-driver](https://github.com/mongodb/mongo-go-driver) |
| Config | [godotenv](https://github.com/joho/godotenv) |
| Frontend | HTML + Tailwind CSS + Vanilla JS |

---

## Project Structure

```
url-shortner/
├── cmd/
│   └── server/
│       └── main.go              # Entry point — wires all layers together
├── configs/
│   └── mongo.go                 # MongoDB connection + index setup
├── controllers/
│   └── url_controller.go        # HTTP handlers (create, redirect, list)
├── middleware/
│   └── logger.go                # Request logger middleware
├── models/
│   ├── url.go                   # URL document struct
│   └── click.go                 # Click event struct
├── repositories/
│   ├── url_repositories.go      # MongoDB CRUD for URLs
│   └── click_repository.go      # MongoDB insert for click events
├── routes/
│   └── routes.go                # chi router setup
├── services/
│   ├── url_services.go          # URL business logic
│   └── click_service.go         # Click tracking logic
├── utils/
│   └── shortener.go             # Random short code generator
├── web/
│   ├── index.html               # Frontend UI
│   └── app.js                   # Frontend JS (fetch API calls)
├── .env                         # Environment variables (not committed)
├── go.mod
└── go.sum
```

---

## Getting Started

### Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- [MongoDB](https://www.mongodb.com/try/download/community) running locally or a [MongoDB Atlas](https://www.mongodb.com/cloud/atlas) connection string

### 1. Clone the repository

```bash
git clone https://github.com/your-username/URL-SHORTNER-GO
cd url-shortner
```

### 2. Create your `.env` file

```env
MONGO_URI=mongodb://localhost:27017
DB_NAME=url_shortener
PORT=8080
```

### 3. Install dependencies

```bash
go mod tidy
```

### 4. Run the server

```bash
go run cmd/server/main.go
```

The server starts on [http://localhost:8080](http://localhost:8080).

---

## API Reference

### Shorten a URL

```
POST /api/v1/shorten
Content-Type: application/json
```

**Request body:**
```json
{
  "url": "https://www.example.com/some/very/long/path"
}
```

**Response:**
```json
{
  "short_url": "http://localhost:8080/aB3xZ9"
}
```

---

### Redirect a short URL

```
GET /{code}
```

Redirects to the original URL with a `302 Found` status. Also records the click event (IP + user agent) and increments the click counter.

---

### List all URLs

```
GET /api/v1/urls
```

**Response:**
```json
[
  {
    "id": "...",
    "original_url": "https://www.example.com",
    "short_code": "aB3xZ9",
    "clicks": 42,
    "created_at": "2024-01-15T10:30:00Z"
  }
]
```

---

## Architecture

The project follows a clean layered architecture with dependency injection:

```
HTTP Request
     │
     ▼
 Middleware (logger)
     │
     ▼
   Routes (chi)
     │
     ▼
 Controller  ──── decodes request / encodes response
     │
     ▼
  Service  ──── business logic (URL validation, code generation)
     │
     ▼
 Repository  ──── MongoDB queries only
     │
     ▼
  MongoDB
```

Each layer only knows about the layer directly below it — controllers call services, services call repositories, repositories talk to the database. This makes each layer independently testable.

---

## MongoDB Collections

### `urls`

| Field | Type | Description |
|---|---|---|
| `_id` | ObjectID | Auto-generated document ID |
| `original_url` | string | The original long URL |
| `short_code` | string | Unique 6-character code (indexed) |
| `clicks` | int | Total redirect count |
| `created_at` | timestamp | Creation time |

A **unique index** is automatically created on `short_code` at startup to prevent duplicates.

### `clicks`

| Field | Type | Description |
|---|---|---|
| `_id` | ObjectID | Auto-generated document ID |
| `short_code` | string | The short code that was clicked |
| `ip_address` | string | Requester IP |
| `user_agent` | string | Requester browser/device info |
| `created_at` | timestamp | Click timestamp |

---
