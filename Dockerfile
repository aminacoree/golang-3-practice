FROM golang:1.25.7-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/app ./cmd/api/main.go

FROM alpine:3.21

WORKDIR /app

RUN addgroup -S app && adduser -S app -G app

COPY --from=builder /out/app /app/app
COPY --from=builder /src/database/migrations /app/database/migrations

EXPOSE 8080

USER app
ENTRYPOINT ["/app/app"]
