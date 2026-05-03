# ---------- STAGE 1: Build ----------
FROM golang:1.24.1-alpine AS build

WORKDIR /app

# Cache de dependencias — se invalida solo si cambian go.mod o go.sum
COPY go.mod go.sum ./
RUN go mod download

# Código fuente
COPY . .

# Build — binario estático, sin dependencias del SO
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" -o agent-core ./cmd/main.go

# ---------- STAGE 2: Runtime ----------
FROM scratch

WORKDIR /app

# Certificados TLS — necesarios para llamadas HTTPS salientes
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

COPY --from=build /app/agent-core .

EXPOSE 8080

ENTRYPOINT ["./agent-core"]