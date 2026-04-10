# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS build
RUN apk add --no-cache ca-certificates git
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /
COPY --from=build /out/api /usr/local/bin/api
COPY migrations /migrations
ENV MIGRATIONS_PATH=/migrations
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
