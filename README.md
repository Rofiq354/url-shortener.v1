# snip. — URL Shortener & QR Generator

> Built with Go (Gin) + SQLite + go-qrcode

## Struktur Project

```
url-shortener/
├── main.go          # Entry point, config, router
├── handler.go       # HTTP handlers (shorten, redirect, QR)
├── storage.go       # SQLite layer (InitDB, SaveURL, GetURL)
├── utils.go         # GenerateCode, IsValidURL
├── go.mod
└── templates/
    ├── index.html   # Single-page UI
    └── 404.html
```

## Quick Start

```bash
# 1. Install dependencies
go mod tidy

# 2. Run
go run .

# 3. Open browser
open http://localhost:8080
```

## Environment Variables

| Variable   | Default                 | Description                  |
| ---------- | ----------------------- | ---------------------------- |
| `PORT`     | `8080`                  | HTTP port                    |
| `DB_PATH`  | `./urls.db`             | SQLite file path             |
| `BASE_URL` | `http://localhost:8080` | Used to build the short link |

```bash
# Example: custom port + production base URL
PORT=3000 BASE_URL=https://snip.io go run .
```

## API Endpoints

| Method | Path        | Description                     |
| ------ | ----------- | ------------------------------- |
| GET    | `/`         | Main UI                         |
| POST   | `/shorten`  | Create short URL → returns JSON |
| GET    | `/:code`    | Redirect to original URL        |
| GET    | `/qr/:code` | Download QR Code as PNG         |

### POST /shorten

**Request:**

```json
{ "url": "https://example.com/very/long/url" }
```

**Response:**

```json
{
  "short_url": "http://localhost:8080/aB3xY7z",
  "short_code": "aB3xY7z",
  "qr_base64": "data:image/png;base64,..."
}
```

## Tech Decisions

- **Gin** — minimal overhead, fast routing
- **modernc.org/sqlite** — pure Go SQLite, zero CGO required
- **crypto/rand** — cryptographically secure code generation
- **WAL mode** — SQLite concurrent reads without blocking writes
- **Hit counter** updated asynchronously (goroutine) → redirect stays < 100ms

## P1 Features (Next)

- [ ] Hit counter display in UI
- [ ] Custom alias support (`/shorten` accept optional `alias` field)
- [ ] Link expiry (TTL column in DB)
