# Shots

Shots is a simple URL shortener written in Go (`net/http`). The main goal of
the project is to provide a ready-to-deploy solution with a two-tier cache:
external cache (Redis/Valkey) plus an in-process cache.

Currently, neither the two-tier caching nor permanent storage is implemented,
so any short URLs created will be lost on a restart.

## Requirements

- Go 1.27.5 or newer

## Running

```sh
go run .
```

The server listens on `0.0.0.0:8080`.

## API Usage

### Shorten a URL

```sh
curl -i -X POST localhost:8080/api/v1/url \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com"}'

HTTP/1.1 201 Created
Content-Type: application/json
{"url":"https://example.com","id":"1KjPDew"}
```

### Follow a Short Link

```sh
curl -i localhost:8080/1KjPDew

HTTP/1.1 302 Found
Location: https://example.com
```

Returns `404 Not Found` for an unknown `id`.

### Health Checking

```sh
curl -i localhost:8080/api/v1/health

HTTP/1.1 200 OK
{"status":"ok"}
```

## Testing

```sh
go test ./...
```

