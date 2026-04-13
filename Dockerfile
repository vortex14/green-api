FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/green-api ./cmd/server

FROM alpine:3.22
WORKDIR /app
RUN addgroup -S app && adduser -S app -G app

COPY --from=builder /bin/green-api /app/green-api
COPY --from=builder /app/web /app/web

EXPOSE 8080
USER app
ENV APP_ADDR=:8080

CMD ["/app/green-api"]
