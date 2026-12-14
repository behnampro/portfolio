# syntax=docker/dockerfile:1

FROM node:26-alpine AS frontend
WORKDIR /src
COPY . .
RUN if [ -f package.json ]; then npm ci && npm run build; fi

FROM golang:1.27-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/public/ ./public/
RUN CGO_ENABLED=0 go build -trimpath -o /out/app .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 laravel \
    && adduser -S -D -u 10001 -G laravel laravel \
    && install -d -o laravel -g laravel /app/storage
WORKDIR /app
COPY --from=backend /out/app ./
COPY --from=backend /src/public/ ./public/
USER laravel
EXPOSE 8000
ENTRYPOINT ["/app/app"]
