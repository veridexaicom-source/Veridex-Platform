# Temporal worker host (services/temporal-worker). Both stages are
# digest-pinned (the same digests as tools/gate14-temporal-worker, resolved
# 2026-09-23); the tag is kept only for readability. Build context: this
# directory.
FROM golang:1.26.4-alpine3.22@sha256:727cfc3c40be55cd1bc9a4a059406b28a059857e3be752aa9d09531e12c20c56 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid=" -o /out/temporal-worker ./cmd/worker \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid=" -o /out/ui-token-proxy ./cmd/ui-token-proxy

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/temporal-worker /temporal-worker
# The Temporal web UI's token proxy (client-auth plan TA-2, D11), run as a
# sidecar of temporal-web with command /ui-token-proxy (render.py).
COPY --from=build /out/ui-token-proxy /ui-token-proxy
# distroless "nonroot": uid/gid 65532.
USER 65532:65532
ENTRYPOINT ["/temporal-worker"]
