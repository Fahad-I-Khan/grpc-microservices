FROM golang:1.26.1-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o gateway ./api-gateway

FROM gcr.io/distroless/static-debian12

WORKDIR /

COPY --from=builder /app/gateway /gateway

EXPOSE 8080

USER nonroot:nonroot

CMD ["./gateway"]