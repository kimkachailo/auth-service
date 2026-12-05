FROM golang:1.27.4 AS builder

WORKDIR /auth-service

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./cmd/auth-service

FROM alpine:3.24.4

WORKDIR /auth-service

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

COPY --from=builder /auth-service/app .

COPY configs/main.yml ./configs/main.yml

USER appuser

EXPOSE 8000

CMD ["./app"]