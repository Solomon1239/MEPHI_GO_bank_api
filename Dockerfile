# многоступенчатая сборка: бинарник собираем здесь, в финальный образ кладём только его

FROM golang:1.23-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /bank-api ./cmd/server

FROM alpine:3.20
WORKDIR /app
# ca-certificates нужны для HTTPS к ЦБ РФ, tzdata для корректных дат
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /bank-api /app/bank-api
EXPOSE 8080
ENTRYPOINT ["/app/bank-api"]
