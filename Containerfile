# Stage 1: Build Vue 3 + Tailwind v4 frontend natively on build host
FROM --platform=$BUILDPLATFORM docker.io/library/node:22-alpine AS web-builder
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Stage 2: Cross-compile static Go single binary with embedded frontend natively
FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.26-alpine AS go-builder
ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_TIME=unknown
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY --from=web-builder /src/web/dist/ ./internal/webui/dist/
RUN MOD=$(go list -m) && \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath \
      -ldflags="-s -w -X ${MOD}/internal/version.Version=${VERSION} -X ${MOD}/internal/version.Commit=${COMMIT} -X ${MOD}/internal/version.BuildTime=${BUILD_TIME}" \
      -o /out/nsrelay ./cmd/nsrelay

# Stage 3: Hardened minimal non-root runtime
FROM docker.io/library/alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 -H -s /sbin/nologin nsrelay
WORKDIR /app
COPY --from=go-builder /out/nsrelay /app/nsrelay
USER 10001:10001
ENV PORT=8080 TZ=Asia/Shanghai
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 CMD ["/app/nsrelay", "healthcheck"]
ENTRYPOINT ["/app/nsrelay"]
