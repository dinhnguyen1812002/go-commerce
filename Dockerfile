FROM golang:1.25.4-trixie AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o app .


# --- Stage 2 ---
FROM alpine:3.19

WORKDIR /app

RUN apk add --no-cache ca-certificates wkhtmltopdf

COPY --from=builder /app/app .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static
COPY --from=builder /app/uploads ./uploads

COPY .env .env

EXPOSE 8080

CMD ["./app"]
