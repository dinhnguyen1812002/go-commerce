FROM golang:1.25.4-trixie AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o app .

# Debian runtime: wkhtmltopdf (PDF invoices) is no longer packaged for Alpine or Debian trixie
FROM debian:bookworm-slim
WORKDIR /app
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates wkhtmltopdf fonts-dejavu-core \
 && rm -rf /var/lib/apt/lists/* \
 && mkdir -p /app/uploads
COPY --from=builder /app/app .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static
# config.LoadConfig() exits without a .env file; real values come from the
# environment (viper AutomaticEnv overrides keys listed in .env.example)
COPY .env.example .env
EXPOSE 8080
CMD ["./app"]
