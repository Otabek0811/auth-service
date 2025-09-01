# Step 1: Build the Go binary
FROM golang:1.25.0 AS builder

# Set the working directory inside the container
WORKDIR /app/auth-service

# Copy go.mod and go.sum files first (for caching dependencies)
COPY go.mod go.sum ./

# Download and cache Go modules
RUN go mod download

# Copy the rest of the application code
COPY . .

# Build the Go binary
# RUN GOOS=linux GOARCH=amd64 go build -o auth-service ./cmd/app
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o auth-service-binary ./cmd/app

# Step 2: Create a lightweight image to run the binary
FROM alpine:latest

# Set the working directory inside the container
WORKDIR /app/auth-service

# # Copy the binary from the builder stage
COPY --from=builder /app/auth-service/auth-service-binary /app/auth-service
COPY --from=builder /app/auth-service/.env /app/auth-service/.env

RUN mkdir -p /app/auth-service/resource
COPY --from=builder /app/auth-service/resource ./resource

# Expose the port your application uses (optional)
EXPOSE 8090

# Command to run the binary
CMD ["/app/auth-service/auth-service-binary"]
