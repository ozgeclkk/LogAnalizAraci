FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o log-analizcisi main.go
FROM alpine:latest
RUN apk add --no-cache tzdata
WORKDIR /root/
COPY --from=builder /app/log-analizcisi .
COPY --from=builder /app/rules ./rules
RUN mkdir -p logs reports
ENTRYPOINT ["./log-analizcisi"]