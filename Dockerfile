FROM golang:1.25-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -o /app/bin/golang-shortener ./main.go

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/bin/golang-shortener .
COPY --from=builder /app/migrations ./migrations

ENTRYPOINT ["./golang-shortener"]
