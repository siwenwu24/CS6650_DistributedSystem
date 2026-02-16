# Use official Go image as build environment
FROM golang:1.23-alpine AS build

# Set working directory
WORKDIR /app

# Copy go.mod and go.sum
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Update dependencies
RUN go mod tidy

# Build the application
RUN go build -o main .

# Use lightweight image for runtime
FROM alpine:latest

WORKDIR /app

# Copy compiled binary from build stage
COPY --from=build /app/main .

# Expose port
EXPOSE 8080

# Run the application
CMD ["./main"]