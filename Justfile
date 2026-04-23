default:
    @just --list

# Build the Go binary
build:
    go build -o flow .

# Build the Docker image
docker-build:
    docker build -t flow .

# Run the application locally
run *ARGS:
    go run . {{ARGS}}

# Run all tests
test *ARGS:
    go test -v ./... {{ARGS}}

# Build everything (binary + docker image)
build-all: build docker-build

# Clean build artifacts
clean:
    rm -f flow
