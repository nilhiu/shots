FROM alpine/curl:8.24.0@sha256:c0385d58fcf456154d1fb1570dcccc4447bd2ca73c4130f2ecb85a37a5af53ac AS rds_cert

RUN mkdir -p /certs && \
    curl -fsSL https://truststore.pki.rds.amazonaws.com/global/global-bundle.pem \
      -o /certs/rds-global-bundle.pem

FROM golang:1.27.5-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder

WORKDIR /src

ARG TARGETOS=linux
ARG TARGETARCH

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /shots .

FROM scratch

COPY --from=builder /shots /shots
COPY --from=rds_cert /certs/rds-global-bundle.pem /etc/ssl/certs/rds-global-bundle.pem

USER 65534:65534

EXPOSE 8080

ENTRYPOINT ["/shots"]
