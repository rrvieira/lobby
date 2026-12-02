# syntax=docker/dockerfile:1

# The build stages run on the build machine's own architecture and Go
# cross-compiles for the target, so building for another one stays fast.

FROM --platform=$BUILDPLATFORM node:26-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH
WORKDIR /src

COPY go.mod ./
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/
COPY --from=web /src/web/dist web/dist
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/lobby ./cmd/lobby

FROM gcr.io/distroless/static-debian13:nonroot

COPY --from=build /out/lobby /lobby

# Mount the folder that holds the file, not the file itself: a file replaced
# by a new one, as git does, stays the old one in a single-file mount.
ENV LINKS_PATH=/config/links.json
EXPOSE 7882

# The image has no shell or curl: the binary checks its own health.
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s CMD ["/lobby", "-healthcheck"]
ENTRYPOINT ["/lobby"]
