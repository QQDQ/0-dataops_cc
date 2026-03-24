FROM golang:1.23-alpine AS builder
WORKDIR /build
RUN apk add --no-cache git make
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o m3-service ./cmd/m3-service
FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai
WORKDIR /app
COPY --from=builder /build/m3-service .
COPY etc /app/etc
EXPOSE 8003
CMD ["./m3-service", "-c", "/app/etc/m3-service.yaml"]

