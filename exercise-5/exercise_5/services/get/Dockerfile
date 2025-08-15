# Stage 1
FROM golang:1.24 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o main

# Stage 2
FROM debian:bookworm-slim

WORKDIR /app
COPY --from=builder /app/main .

ENV DATABASE_URI="mongodb://mongo:27017"
EXPOSE 8080
CMD ["./main"]
