
# Stage 1: Build Go application
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Copy Go dependency files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Compile Go application
RUN CGO_ENABLED=0 GOOS=linux go build -o gochat .

# Stage 2: Runtime image
FROM alpine:3.22

WORKDIR /app

# Install CA certificates
RUN apk add --no-cache ca-certificates

# Copy compiled application
COPY --from=builder /app/gochat .

# Copy frontend
COPY static ./static

EXPOSE 8080

CMD ["./gochat"]
