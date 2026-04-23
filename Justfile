default:
    @just --list

# Build the Go binary
go-build: test
    go build -o flow .

# Build the Docker image
docker-build:
    docker build -t flow .

build: go-build docker-build

# Run the application locally
run +args='8080': build
    docker run -p {{args}}:8080 flow

# Run all tests
test *ARGS:
    go test -v ./... {{ARGS}}

# Build everything (binary + docker image)
build-all: build docker-build

# Clean build artifacts
clean:
    rm -f flow
