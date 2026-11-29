# Production image: a static grafterm binary on distroless (CA certs, tzdata, non-root user).
# Cross-compiles on the build host, so `docker buildx build --platform linux/arm64,linux/amd64` is fast.
FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine AS build

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.Version=${VERSION}" -o /out/grafterm ./cmd/grafterm

FROM gcr.io/distroless/static-debian13:nonroot

COPY --from=build /out/grafterm /usr/local/bin/grafterm
# grafterm reads ./dashboard.json and writes ./grafterm.log by default; nonroot can write here.
WORKDIR /home/nonroot
ENTRYPOINT ["/usr/local/bin/grafterm"]
