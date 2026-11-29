# Multi-stage build for vga-mcp. No secrets are baked into the image.
FROM golang:1.27.4-alpine AS builder
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/vga-mcp ./cmd/vga-mcp

FROM alpine:3.21.3
RUN apk add --no-cache ca-certificates \
  && adduser -D -H -u 10001 appuser
WORKDIR /home/appuser
COPY --from=builder /out/vga-mcp /usr/local/bin/vga-mcp
USER appuser
EXPOSE 8080
ENTRYPOINT ["vga-mcp"]
CMD ["--http", "127.0.0.1:8080"]
