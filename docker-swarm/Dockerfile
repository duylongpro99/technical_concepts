FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY main.go .
RUN go mod init docker-swarm-demo && \
    go build -o demo-service main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/demo-service .
EXPOSE 8080
CMD ["./demo-service"]