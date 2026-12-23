# syntax=docker/dockerfile:1

FROM golang:1.26.12-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o /out/donation-service .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates \
    && addgroup -S -g 10001 app \
    && adduser -S -D -H -u 10001 -G app app

WORKDIR /app
COPY --from=builder /out/donation-service /app/donation-service

USER 10001:10001
ENV PORT=8082
EXPOSE 8082
ENTRYPOINT ["/app/donation-service"]
