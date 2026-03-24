FROM golang:1.23-alpine AS builder
WORKDIR /build
RUN apk add --no-cache git make
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o m4-service ./cmd/m4-service
FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai
WORKDIR /app
COPY --from=builder /build/m4-service .
COPY etc /app/etc
EXPOSE 8004
CMD ["./m4-service", "-c", "/app/etc/m4-service.yaml"]

