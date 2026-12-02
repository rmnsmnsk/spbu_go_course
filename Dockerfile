FROM golang:1.26.4-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /catalog-service ./cmd/movie-service

FROM alpine:3.23

RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app

COPY --from=builder /catalog-service /catalog-service

USER app

EXPOSE 8080 9090

ENTRYPOINT ["/catalog-service"]
