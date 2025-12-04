FROM golang:1.21-alpine AS builder
WORKDIR /src
COPY . .
RUN apk add --no-cache git && \
    cd ltApi && \
    go mod tidy && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/app ./cmd/app

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /out/app /app/app
COPY ltApi/configs/config.yaml /app/configs/config.yaml
ENV GIN_MODE=release
EXPOSE 8091
ENTRYPOINT ["/app/app"]

