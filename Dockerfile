# Use the base Golang image with version 1.21
FROM golang:1.21

# Set the working directory inside the container
WORKDIR /app

# Copy necessary files into the container
COPY cmd/main.go .
COPY go.mod .
COPY go.sum .
COPY . .

# Display the contents of the working directory for debugging
RUN ls -al

# Download Go module dependencies
RUN go mod download

# Build the Go application
RUN go build -o forum .

# Default command to execute when the container starts
CMD ["./forum"]

#docker build -t forum-app .
#docker run -p 8080:8080 forum-app
