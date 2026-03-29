# Dockerfile Examples

## API Gateway Dockerfile

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api ./cmd/api

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/api .

# Copy config
COPY configs/go/api.yaml ./config.yaml

EXPOSE 8080

CMD ["./api"]
```

## Market Service Dockerfile

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o market ./cmd/market

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/market .
COPY configs/go/market.yaml ./config.yaml

EXPOSE 8081

CMD ["./market"]
```

## Scheduler Dockerfile

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o scheduler ./cmd/scheduler

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/scheduler .
COPY configs/go/scheduler.yaml ./config.yaml

EXPOSE 8082

CMD ["./scheduler"]
```

## Risk Engine Dockerfile

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o risk ./cmd/risk

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/risk .
COPY configs/go/risk.yaml ./config.yaml

EXPOSE 8083

CMD ["./risk"]
```

## Worker Dockerfile

```dockerfile
FROM node:18-alpine AS builder

WORKDIR /app

COPY package*.json ./
RUN npm ci --only=production

COPY . .

RUN npm run build

FROM node:18-alpine

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/package*.json ./
COPY --from=builder /app/dist ./dist

COPY configs/node/execution.yaml ./config.yaml

EXPOSE 3000

CMD ["node", "dist/index.js"]
```

## OpenClaw Agent Dockerfile

```dockerfile
FROM openclaw/openclaw:latest

WORKDIR /app

# Copy agent configuration
COPY agents/config.yaml ./config.yaml

# Copy agent skills
COPY agents/skills/ ./skills/

# Copy agent code
COPY agents/agents/ ./agents/

CMD ["openclaw", "run", "--config", "config.yaml"]
```

## Nginx Dockerfile

```dockerfile
FROM nginx:alpine

# Copy nginx configuration
COPY nginx/nginx.conf /etc/nginx/nginx.conf

# Copy SSL certificates
COPY nginx/ssl /etc/nginx/ssl

# Copy static files (if any)
COPY web/dist /usr/share/nginx/html

EXPOSE 80 443

CMD ["nginx", "-g", "daemon off;"]
```

## Multi-Stage Build for Optimization

```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api ./cmd/api

# Test stage
FROM alpine:latest AS test

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/api ./api

RUN ./api --test

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/api .

COPY configs/go/api.yaml ./config.yaml

EXPOSE 8080

CMD ["./api"]
```
