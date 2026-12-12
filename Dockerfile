# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.
#
# Build:  docker build -t toolbook .
# Run:    docker run -d --name toolbook -p 127.0.0.1:7777:7777 -v toolbook:/data toolbook
# Publish the port on 127.0.0.1 only — ToolBook must never face the network.

ARG GO_VERSION=1.27.5

FROM node:22-slim AS web
WORKDIR /src
RUN corepack enable && corepack prepare pnpm@10.34.9 --activate
COPY web/package.json web/pnpm-lock.yaml ./web/
RUN cd web && pnpm install --frozen-lockfile
COPY . .
RUN cd web && pnpm build \
 && cp node_modules/simple-icons/icons/*.svg ../internal/icons/simpleicons/ \
 && node scripts/csp-hashes.mjs && node scripts/components.mjs

FROM golang:${GO_VERSION} AS build
ARG TOOLBOOK_VERSION=dev
ARG TOOLBOOK_COMMIT=none
ARG TOOLBOOK_DATE=unknown
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/out/ internal/app/webout/
COPY --from=web /src/internal/icons/simpleicons/ internal/icons/simpleicons/
RUN mkdir -p internal/coredata/files/tools internal/coredata/files/workflows internal/coredata/files/icons \
 && cp data/tools/*.json internal/coredata/files/tools/ \
 && cp data/catalogue-changes.json internal/coredata/files/ \
 && cp data/icons/* internal/coredata/files/icons/ \
 && (cp data/workflows/*.json internal/coredata/files/workflows/ 2>/dev/null || true)
RUN make toolbook GO="CGO_ENABLED=0 go" VERSION="$TOOLBOOK_VERSION" COMMIT="$TOOLBOOK_COMMIT" DATE="$TOOLBOOK_DATE" \
 && mv toolbook /toolbook \
 && install -d -m 0700 /initial-data \
 && touch /initial-data/.keep

FROM gcr.io/distroless/static-debian12:nonroot
ENV TOOLBOOK_IN_DOCKER=1
COPY --from=build /toolbook /toolbook
COPY --from=build --chown=65532:65532 /initial-data/ /data/
VOLUME /data
EXPOSE 7777
USER nonroot
ENTRYPOINT ["/toolbook", "serve", "--data-dir", "/data"]
