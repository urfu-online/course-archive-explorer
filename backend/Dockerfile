# Production multi-stage build
FROM golang:1.22-alpine AS builder
WORKDIR /src
RUN apk add --no-cache gcc musl-dev sqlite-dev
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates sqlite-libs
WORKDIR /app
COPY --from=builder /server /app/server
ENV DATA_DIR=/app/data
EXPOSE 8080
ENTRYPOINT ["/app/server"]
