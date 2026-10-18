FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux \
    go build -o tankrush-server ./cmd/server


FROM alpine:3.22

WORKDIR /app

COPY --from=builder /app/tankrush-server .

EXPOSE 8080

CMD ["./tankrush-server"]