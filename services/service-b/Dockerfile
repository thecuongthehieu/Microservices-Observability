FROM golang:1.26-alpine AS builder
WORKDIR /workspace

COPY go.mod go.sum ./
RUN go mod download

COPY shared/ shared/
COPY services/service-b/ services/service-b/

RUN go build -o /app ./services/service-b/cmd/

FROM alpine:latest
RUN apk --no-cache add ca-certificates
COPY --from=builder /app /app
EXPOSE 8082
ENTRYPOINT ["/app"]
