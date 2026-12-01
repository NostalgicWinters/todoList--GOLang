FROM golang:1.27.3-alpine AS builder

WORKDIR /app

COPY go.* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /todo-api ./cmd/api

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /todo-api .

EXPOSE 8000

CMD ["./todo-api"]
