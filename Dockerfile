FROM golang:1.25.1 AS builder

WORKDIR /app

# copy mod files first to leverage Docker cache
COPY go.mod go.sum ./
RUN go env -w GOPROXY=https://proxy.golang.org,direct
RUN apt-get update && apt-get install -y build-essential libsqlite3-dev ca-certificates git && rm -rf /var/lib/apt/lists/*

# copy rest of source
COPY . .

# enable cgo because sqlite driver needs it; build for linux/amd64
ENV CGO_ENABLED=1 GOOS=linux GOARCH=amd64
RUN go mod download
RUN go build -mod=mod -o /server ./cmd/server

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /
COPY --from=builder /server /server

EXPOSE 8080

ENTRYPOINT ["/server"]