# go-url-shortener

Production-ready URL Shortener in Go with Redis caching, PostgreSQL persistence, analytics tracking, and clean architecture.

## Features

- **URL Shortening**: Generate short URLs from long ones with optional custom aliases.
- **Redirection**: Redirect short URLs to original URLs.
- **Caching**: Redis for fast lookups.
- **Persistence**: PostgreSQL for storing URLs.
- **Rate Limiting**: Per-IP rate limiting using Redis.
- **Logging**: Structured logging with Zerolog.
- **Clean Architecture**: Organized into layers (API, business logic, repository).

## Prerequisites

- Go 1.25.1 or later
- PostgreSQL
- Redis
- Docker (for deployments)

## Installation

1. Clone the repository:
   ```sh
   git clone https://github.com/akshaym-5/go-url-shortener.git
   cd go-url-shortener
   ```

2. Install dependencies:
   ```sh
   go mod tidy
   ```

3. Set up environment variables (see [`.env.development`](.env.development)):
   - `PORT`: Server port (default: 8080)
   - `DATABASE_URL`: PostgreSQL connection string
   - `REDIS_ADDR`: Redis address
   - `BASE_URL`: Base URL for short links
   - `RATE_LIMIT_PER_MIN`: Rate limit per minute (default: 60)
   - `LOG_LEVEL`: Logging level (debug, info, error)

4. Run the application:
   ```sh
   make run
   ```

## API Endpoints

- `POST /api/v1/shorten`: Create a short URL.
  - Request body: `{"original_url": "https://example.com", "custom_alias": "optional"}`
  - Response: `{"short_url": "http://localhost:8080/abc123"}`

- `GET /:id`: Redirect to the original URL.

- `DELETE /api/v1/:id`: Soft delete a short URL (marks as deleted, prevents redirection).

## Building

To build the project:
```sh
make build
```

This creates a binary `url_shortener`.

## Running with Docker

Use the provided `deployments/docker-compose.yml` for local development:
```sh
docker-compose up
```

## Project Structure

- `cmd/api`: Main application entry point.
- `internal/api`: HTTP handlers and routing.
- `internal/app`: Application initialization and server.
- `internal/config`: Configuration loading.
- `internal/shortener`: Business logic for URL shortening.
- `pkg/logger`: Logging utilities.
- `pkg/utils`: Utility functions.

## License

MIT License. See `LICENSE` for details.