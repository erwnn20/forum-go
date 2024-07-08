# Use the base Golang image with version 1.21
FROM golang:1.21

# Metadata as defined by the Open Containers Initiative
LABEL org.opencontainers.image.title="Forum Web Server"
LABEL org.opencontainers.image.description="Forum Web Server written in Go"
LABEL org.opencontainers.image.version="1.0"
LABEL org.opencontainers.image.authors="Melvin, Erwann, Hildrich, Corentin"
LABEL org.opencontainers.image.licenses="Apache-2.0"

# Set the working directory inside the container
WORKDIR /app

# Copy necessary files into the container
COPY cmd/forum/main.go .
COPY go.mod .
COPY go.sum .
COPY . .

# Copy the certificates into the container
COPY server.crt .
COPY server.key .

# Copy the .env file into the container
COPY .env .

# Display the contents of the working directory for debugging
RUN ls -al

# Download Go module dependencies
RUN go mod download

# Install godotenv package
RUN go get github.com/joho/godotenv

# Build the Go application
RUN go build -o forum .

# Expose port 443 for HTTPS
EXPOSE 443

# Default command to execute when the container starts
CMD ["./forum"]

#docker build -t forum-app .
#docker run -p 8080:8080 forum-app
