# syntax=docker/dockerfile:1

FROM golang:alpine AS builder
WORKDIR /src

ENV CGO_ENABLED=0 GOTOOLCHAIN=auto

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
RUN go build -trimpath -ldflags="-s -w" -o /out/mailpit-mcp .

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /out/mailpit-mcp /mailpit-mcp

USER 65532:65532
ENTRYPOINT ["/mailpit-mcp"]
