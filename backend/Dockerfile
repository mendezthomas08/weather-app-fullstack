FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .


RUN go build -o main ./cmd/main.go

# Stage 2: Create the final image
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app .

EXPOSE 8000

CMD ["./main"]
