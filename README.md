# Shots

Shots is a simple URL shortener written in Go (`net/http`). The main goal of
the project is to provide a ready-to-deploy solution with a two-tier cache:
external cache (Redis/Valkey) plus an in-process cache.

Currently, two-tier caching isn't implemented, so the performance is
fully dependent on the database (or the in-memory store).

## Requirements

- Go 1.27.5 or newer (to run or test locally)
- PostgreSQL (optional, required for persistence)
- Docker (optional, to build or run the container image)
- [Hurl](https://hurl.dev/) (optional, to run integration tests)
- [OpenTofu](https://opentofu.org/) `~> 1.13` (optional, to deploy AWS infrastructure)

## Running

### Locally

```sh
# for no persistent storage (only in-memory)
go run .

# if you have postgres running
DATABASE_DSN="postgres://..." go run .
```

The server listens on `0.0.0.0:8080`.

### Docker

> [!WARNING]
> By default, unless you provide `-e DATABASE_DSN="postgres://..."`,
> Shots won't retain data across restarts. If this is unacceptable to
> your use case, check out the [Docker Compose](#docker-compose)
> section.

Run the published image from GitHub Container Registry:

```sh
docker run --rm -p 8080:8080 ghcr.io/nilhiu/shots:latest
```

Or build and run locally:

```sh
docker build -t shots .
docker run --rm -p 8080:8080 shots
```

### Docker Compose

> [!WARNING]
> When using Docker Compose, always remember to set the `DB_PASSWORD`
> environment variable. Otherwise, the password for the `shots` database user
> defaults to `"shots"`.

The Docker Compose file provided in the repository uses the published `:latest`
tagged version of Shots. It also deploys PostgreSQL 19 for persistence.

```sh
DB_PASSWORD="<secret-password>" docker compose up
```

If you want to instead build the image locally and use that, comment out the
`image: ghcr.io/nilhiu/shots:latest` line and uncomment the `build` block.

```sh
DB_PASSWORD="<secret-password>" docker compose up --build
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

### Go Tests

> [!WARNING]
> PostgreSQL tests use `TRUNCATE TABLE urls` for cleanup. Point `TEST_DATABASE_DSN`
> at a dedicated test database to avoid data loss.

```sh
# run pure unit tests
go test -short ./...

# run full tests (postgres required)
TEST_DATABASE_DSN="postgres://..." go test ./...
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
