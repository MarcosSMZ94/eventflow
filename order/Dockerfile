FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/order-api ./cmd/api

FROM alpine:3.21

RUN adduser -D -H appuser
USER appuser

WORKDIR /app
COPY --from=builder /bin/order-api /app/order-api

EXPOSE 8080

ENTRYPOINT ["/app/order-api"]
