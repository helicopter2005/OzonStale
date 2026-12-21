FROM golang:1.27.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/dispatch ./cmd/app


FROM alpine:3.23

WORKDIR /app

COPY --from=builder /app/dispatch .

USER 10001:10001

EXPOSE 50053

CMD ["./dispatch"]