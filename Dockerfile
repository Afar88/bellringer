# Build the keeper binary.
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY keeper/go.mod ./keeper/go.mod
COPY keeper/*.go ./keeper/
WORKDIR /src/keeper
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/bellringer-keeper .

# Install the exact gnokey release already used by the GitHub Actions workflows.
FROM debian:bookworm-slim AS gnokey
ARG GNOKEY_VERSION=v1.8.0
ARG GNOKEY_SHA256=e4134be62c6f57212ca4817d8f591fd489081fb52bc9391a91f6e73cbc33c9eb
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates coreutils curl \
    && rm -rf /var/lib/apt/lists/* \
    && curl --fail --location --silent --show-error \
      "https://github.com/gnolang/gno/releases/download/${GNOKEY_VERSION}/gnokey_linux_amd64" \
      --output /usr/local/bin/gnokey \
    && printf '%s  %s\n' "${GNOKEY_SHA256}" /usr/local/bin/gnokey | sha256sum -c \
    && chmod 0755 /usr/local/bin/gnokey \
    && /usr/local/bin/gnokey version 2>&1 | tee /tmp/gnokey-version \
    && grep -F "${GNOKEY_VERSION}" /tmp/gnokey-version

# Small runtime image; no compiler or build tools are shipped.
FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY --from=gnokey /usr/local/bin/gnokey /usr/local/bin/gnokey
COPY --from=build /out/bellringer-keeper /usr/local/bin/bellringer-keeper

ENV KEEPER_MODE=daemon \
    KEEPER_POLL_INTERVAL=2s \
    GNOLAND_CHAIN_ID=onyx-1 \
    GNOLAND_RPC=https://rpc.onyx.testnets.gno.land:443

ENTRYPOINT ["/usr/local/bin/bellringer-keeper"]
