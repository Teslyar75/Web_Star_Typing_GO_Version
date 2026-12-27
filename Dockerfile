# syntax=docker/dockerfile:1

FROM golang:1.27.5-bookworm AS build
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/startyping-web ./cmd/startyping-web

FROM debian:bookworm-slim
RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates curl \
	&& rm -rf /var/lib/apt/lists/* \
	&& useradd --system --home /app --shell /usr/sbin/nologin startyping
WORKDIR /app
COPY --from=build /out/startyping-web /usr/local/bin/startyping-web
RUN mkdir -p /data /app/frontend/dist \
	&& chown -R startyping:startyping /data /app
USER startyping
ENV LISTEN=0.0.0.0:8090 \
	DATA_DIR=/data \
	DATABASE=/data/star_typing.db \
	WEB_DIR=/app \
	DIST_DIR=/app/frontend/dist \
	TTS_CACHE_DIR=/data/tts \
	PURE_GO=1 \
	CGO_ENABLED=0
EXPOSE 8090
VOLUME ["/data"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
	CMD ["curl", "-fsS", "http://127.0.0.1:8090/healthz"]
ENTRYPOINT ["/usr/local/bin/startyping-web"]
