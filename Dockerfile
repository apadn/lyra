FROM --platform=$BUILDPLATFORM golang:1.23-alpine AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
ENV GOPROXY=https://goproxy.cn,direct \
    CGO_ENABLED=0
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -buildvcs=false \
    -ldflags="-s -w -X main.version=${VERSION}" -o /out/lyra .

FROM alpine:3.20
RUN apk add --no-cache ffmpeg ca-certificates tzdata \
    && rm -rf /var/cache/apk/*
ENV LYRA_PORT=4533 \
    LYRA_MUSIC_DIR=/music \
    LYRA_DATA_DIR=/data
WORKDIR /app
COPY --from=build /out/lyra /usr/local/bin/lyra
RUN mkdir -p /data /music
EXPOSE 4533
VOLUME ["/data", "/music"]
HEALTHCHECK --interval=30s --timeout=4s --start-period=15s --retries=3 \
    CMD wget -qO- "http://127.0.0.1:${LYRA_PORT}/healthz" >/dev/null 2>&1 || exit 1
ENTRYPOINT ["/usr/local/bin/lyra"]
