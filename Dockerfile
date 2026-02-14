# Stage 1: Build Go binary
FROM golang:1.21-alpine AS backend
WORKDIR /app
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 go build -o server main.go

# Stage 2: Runtime
FROM alpine:3.20
RUN apk add --no-cache ffmpeg python3 py3-pip \
    && python3 -m pip install --break-system-packages yt-dlp \
    && mkdir -p /app/downloads

WORKDIR /app
COPY --from=backend /app/server ./
COPY webui/build ./webui/build/

EXPOSE 8080
CMD ["./server"]
