FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -o flow .

FROM alpine:3.19

WORKDIR /app
COPY --from=builder /app/flow .

EXPOSE 8080
ENTRYPOINT ["./flow"]
