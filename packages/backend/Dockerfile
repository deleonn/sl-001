FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o server ./cmd/server

FROM alpine:3.21

RUN apk --no-cache add ca-certificates wget

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 8080

ENV APP_ENV=production
ENV SERVER_PORT=8080

CMD ["./server"]
