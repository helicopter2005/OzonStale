FROM golang:1.27.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/gateway ./cmd/app


FROM alpine:3.23

WORKDIR /app

COPY --from=builder /app/gateway .

COPY --from=builder /app/internal/pb/swagger ./internal/pb/swagger

USER 10001:10001

EXPOSE 8080

CMD ["./gateway"]