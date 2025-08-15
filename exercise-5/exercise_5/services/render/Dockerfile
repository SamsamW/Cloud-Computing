# Use the official Golang image to build the Go app
FROM golang:1.24 AS builder

# Set the Current Working Directory inside the container
WORKDIR /app

# Copy go.mod and go.sum to download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY . .

# Build the Go app
RUN go build -o main

# Use a minimal image for production
FROM debian:bookworm-slim

# Set working directory
WORKDIR /app

# Copy the built Go binary from the builder
COPY --from=builder /app/main .

# Copy any static files (e.g., HTML)
COPY --from=builder /app/views ./views
COPY --from=builder /app/css ./css

# Expose the port your app runs on (replace with your app's actual port)
EXPOSE 8080

# Define environment variable in container (optional default, can be overwritten at runtime)
ENV DATABASE_URI="mongodb://mongo:27017"

# Command to run the executable
CMD ["./main"]
