# Stage 1: Build the Go binary
FROM golang:alpine AS builder
WORKDIR /app

# Download dependencies first (cached unless go.mod/go.sum change)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code and build statically linked binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/ecommerce-server ./cmd/api

# Stage 2: Minimal production runtime image
FROM alpine:3.20

WORKDIR /app

# Copy compiled binary and static frontend files
COPY --from=builder /app/ecommerce-server .
COPY ./web ./web

EXPOSE 8080
CMD ["./ecommerce-server"]