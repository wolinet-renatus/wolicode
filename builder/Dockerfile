# Author: Renatus Bernardo, Wolinet AI
# Stage 1: Build Go AI Builder Agent
FROM golang:1.25-alpine AS builder
ENV GOTOOLCHAIN=auto
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/coder-builder .

# Stage 2: Node 22 runtime (required for npm install / npm run build in project workspaces)
FROM node:22-alpine
RUN apk add --no-cache ca-certificates tzdata git curl
WORKDIR /app
COPY --from=builder /out/coder-builder /app/coder-builder
COPY prompts /app/prompts
RUN mkdir -p /app/workspaces /app/storage

ENV CODER_WORKSPACES_DIR=/app/workspaces
EXPOSE 8891
ENTRYPOINT ["/app/coder-builder"]
CMD ["--host=0.0.0.0", "--port=8891", "--key=coder-local-dev-key"]
