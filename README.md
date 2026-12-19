# Shots

Shots is a simple URL shortener written in Go (`net/http`). The main goal of
the project is to provide a ready-to-deploy solution with a two-tier cache:
external cache (Redis/Valkey) plus an in-process cache.

Currently, neither the two-tier caching nor permanent storage is implemented,
so any short URLs created will be lost on a restart.

## Requirements

- Go 1.27.5 or newer (to run or test locally)
- Docker (optional, to build or run the container image)
- [Hurl](https://hurl.dev/) (optional, to run integration tests)
- [OpenTofu](https://opentofu.org/) `~> 1.13` (optional, to deploy AWS infrastructure)

## Running

### Locally

```sh
go run .
```

The server listens on `0.0.0.0:8080`.

### Docker

Run the published image from GitHub Container Registry:

```sh
docker run --rm -p 8080:8080 ghcr.io/nilhiu/shots:latest
```

Or build and run locally:

```sh
docker build -t shots .
docker run --rm -p 8080:8080 shots
```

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

The `url` must be a valid `http` or `https` URL with a hostname; malformed JSON
or invalid URLs return `400 Bad Request`.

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

### Unit Tests

```sh
go test ./...
```

### Integration Tests

With a server running (locally or on AWS), run the [Hurl](https://hurl.dev/)
test suite in `testing/`:

```sh
hurl testing --test --variable=host="http://localhost:8080"
```

## Infrastructure

OpenTofu configurations for deploying Shots on AWS live under [`aws/`](./aws/README.md):

- [`aws/bootstrap`](./aws/bootstrap/README.md): One-time account setup (CI/CD access and remote state).
- [`aws/infra`](./aws/infra/README.md): Application deployment stack.
