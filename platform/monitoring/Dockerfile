FROM golang:1.22-alpine AS builder

WORKDIR /workspace

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/demo-service ./platform/monitoring/cmd/demo-service

FROM alpine:3.20

WORKDIR /app
COPY --from=builder /out/demo-service /app/demo-service

EXPOSE 8080

ENTRYPOINT ["/app/demo-service"]
