FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o iqbal-laundry ./cmd/api

FROM alpine:latest
RUN apk add --no-cache tzdata ca-certificates
WORKDIR /app
COPY --from=builder /app/iqbal-laundry .
EXPOSE 8080
CMD ["./iqbal-laundry"]