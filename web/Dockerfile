# Author: Renatus Bernardo, Wolinet AI
# Stage 1: Build React/Inertia frontend assets
FROM node:22-alpine AS frontend
WORKDIR /src
COPY package.json package-lock.json* ./
RUN npm ci --legacy-peer-deps --no-audit --no-fund
COPY . .
RUN npm run build

# Stage 2: Build Laravel Go binary
FROM golang:1.25-alpine AS backend
ENV GOTOOLCHAIN=auto
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/public/build ./public/build
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/coder-web .

# Stage 3: Minimal production runtime
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata curl
WORKDIR /app
COPY --from=backend /out/coder-web /app/coder-web
COPY --from=frontend /src/public /app/public
COPY lang /app/lang
COPY storage/app/private/templates /app/storage/app/private/templates
RUN mkdir -p /app/storage/logs /app/storage/app/public /app/workspaces

ENV APP_NAME=Wolicode \
    APP_ENV=production \
    CODER_WORKSPACES_DIR=/app/workspaces

EXPOSE 8003 8002
ENTRYPOINT ["/app/coder-web"]
CMD ["serve", "--host=0.0.0.0", "--port=8003"]
