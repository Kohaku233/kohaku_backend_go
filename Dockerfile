FROM golang:1.25-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 go build -o kohaku-blog ./cmd/

FROM alpine:latest

RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /app/kohaku-blog .
COPY config.example.yaml config.yaml

RUN mkdir -p uploads

EXPOSE 8080

CMD ["./kohaku-blog"]
