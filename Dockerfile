# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Install necessary build dependencies
RUN apk add --no-cache git

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the application (main.go is now at the root)
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./main.go

# Run stage
FROM alpine:latest

WORKDIR /app

# Copy the pre-built binary
COPY --from=builder /app/main .
COPY .env.example .env

# Expose port
EXPOSE 8000

# Run the binary
CMD ["./main"]
