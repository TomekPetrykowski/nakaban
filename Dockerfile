# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json* web/bun.lock* ./
RUN npm install --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/
COPY --from=web /src/web/dist web/dist
ARG VERSION=dev
ARG TARGETOS
ARG TARGETARCH
# Pure Go (modernc SQLite), so cross-compiling needs no emulation.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/nakaban ./cmd/nakaban \
 && mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=go /out/nakaban /nakaban
# The image runs as nonroot (65532); a new volume copies this directory's owner.
COPY --from=go --chown=65532:65532 /out/data /data
ENV NAKABAN_ADDR=:8080 NAKABAN_DATA_DIR=/data
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --retries=3 CMD ["/nakaban", "healthcheck"]
ENTRYPOINT ["/nakaban"]
CMD ["serve"]
