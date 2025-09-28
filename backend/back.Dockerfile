# Build stage
FROM golang:1.17 as builder

WORKDIR /app
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /golang-postgres-api

# Final stage
FROM alpine:latest

WORKDIR /root/
COPY --from=builder /golang-postgres-api .

EXPOSE 8080
CMD ["./golang-postgres-api"]
