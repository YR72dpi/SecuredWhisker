# Build stage
FROM golang:1.26.11 AS builder

WORKDIR /app

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server .

RUN chmod +x /app/server

##############################################################
# Runtime stage
FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates

# Copy the binary from the builder stage
COPY --from=builder /app/server /app/server

# Persistent storage for the service's RSA and JWT key pairs
VOLUME ["/app/config/keys", "/app/config/jwt"]

EXPOSE 8000

CMD ["/app/server"]
