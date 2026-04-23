# Flow Alert Routing Engine

## Overview

The sample application in this repository has been build using Go 1.25. API
structures are implemented as Go structs using Go's built-in JSON serialization
support. The API endpoints are implemented using the `net/http` package, and
persistence is implemented using in-memory maps protected by Mutexes. The
application is designed to be simple and straightforward, with a focus on
correctness and clarity rather than optimal performance or scalability.

## Usage

If you have `just` installed, you can build and run the application with:

```bash
just run
```

This will run tests, compile a binary, build a Docker image, and run a container.

To do this all manually, you can run the tests with:

```bash
go test ./...
```

Build the executable:

```bash
go build -o flow .
```

Build the docker image:

```bash
docker build -t flow .
```

And finally, run a container:

```bash
docker run -p 8080:8080 flow
```

