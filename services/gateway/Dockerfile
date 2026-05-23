FROM golang:1.26-alpine AS builder
WORKDIR /workspace

COPY go.mod go.sum ./
RUN go mod download

COPY shared/ shared/
COPY services/gateway/ services/gateway/

RUN go build -o /app ./services/gateway/cmd/

FROM alpine:latest
RUN apk --no-cache add ca-certificates
COPY --from=builder /app /app
EXPOSE 8080
ENTRYPOINT ["/app"]
