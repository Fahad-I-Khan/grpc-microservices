# Build stage
FROM golang:1.26.1-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o service ./server

# Run stage
FROM gcr.io/distroless/static-debian12

WORKDIR /

COPY --from=builder /app/service /service

EXPOSE 50051

USER nonroot:nonroot

CMD ["./service"]