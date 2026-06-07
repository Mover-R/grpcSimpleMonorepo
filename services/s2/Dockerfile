FROM golang:1.26.3-alpine AS builder

WORKDIR /app

COPY pkg/ ./pkg/
COPY gen/ ./gen/
COPY services/s2/ ./services/s2/

WORKDIR /app/services/s2

RUN GOWORK=off go mod download

RUN CGO_ENABLED=0 GOOS=linux GOWORK=off go build -o /main ./cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /main .
RUN chmod +x ./main 
COPY services/s2/config/ ./config/

EXPOSE 50051

CMD ["sh", "-c", "./main -config ./config/${APP_ENV}.yaml"]
