# —— 前端 ——
FROM node:20-alpine AS frontend
WORKDIR /build
COPY package.json package-lock.json ./
COPY frontend/package.json frontend/package-lock.json ./frontend/
RUN npm ci
COPY frontend ./frontend
RUN npm run build

# —— Go 二进制 ——
FROM golang:1.22-alpine AS gobuild
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY --from=frontend /build/web/dist ./web/dist
COPY web/static ./web/static
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server

# —— 运行镜像 ——
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=gobuild /server ./server
COPY --from=gobuild /src/web/dist ./web/dist
COPY --from=gobuild /src/web/static ./web/static
RUN mkdir -p /app/data /app/uploads

ENV APP_ADDR=0.0.0.0:8080
ENV DATABASE_PATH=/app/data/app.db
ENV UPLOAD_DIR=/app/uploads

EXPOSE 8080
CMD ["./server"]
