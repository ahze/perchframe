# Multi-stage FreeBSD-native OCI Containerfile for PerchFrame
ARG BASE_VERSION=15
ARG VERSION=dev

FROM ghcr.io/daemonless/base:${BASE_VERSION} AS builder

RUN pkg update && pkg install -y --no-repo-update \
    go124 \
    node22 \
    npm-node22 \
    ca_root_nss && \
    pkg clean -ay

WORKDIR /src
COPY web/package.json web/package-lock.json ./web/
RUN cd web && npm ci

ARG VERSION=dev
COPY . .
RUN cd web && npm run build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/perchframed ./cmd/perchframed

FROM ghcr.io/daemonless/base:${BASE_VERSION}

LABEL org.opencontainers.image.title="PerchFrame" \
      org.opencontainers.image.description="Countertop digital bird display and frame command center for BirdNET-Go" \
      org.opencontainers.image.url="https://perchframe.org" \
      org.opencontainers.image.source="https://github.com/ahze/perchframe" \
      org.opencontainers.image.licenses="MIT"

RUN pkg update && pkg install -y --no-repo-update ca_root_nss && pkg clean -ay && \
    mkdir -p /data && chown 1000:1000 /data

COPY --from=builder /out/perchframed /usr/local/bin/perchframed

ENV PERCHFRAME_LISTEN=":8082" \
    PERCHFRAME_DATA_DIR="/data"

VOLUME ["/data"]
EXPOSE 8082

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD fetch -qo /dev/null http://127.0.0.1:8082/healthz || exit 1

USER 1000:1000
ENTRYPOINT ["/usr/local/bin/perchframed"]
