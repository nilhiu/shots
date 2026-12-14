FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /shots .

FROM scratch

COPY --from=builder /shots /shots

USER 65534:65534

EXPOSE 8080

CMD ["/shots"]
