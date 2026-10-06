# NATS JetStream infra (services/nats-jetstream): reconciler + dead-letter
# mover share one image, one binary each. Digest-pinned stages, same digests as
# services/temporal-worker. Build context: this directory.
FROM golang:1.26.4-alpine3.22@sha256:727cfc3c40be55cd1bc9a4a059406b28a059857e3be752aa9d09531e12c20c56 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd ./cmd
COPY internal ./internal
COPY declarations ./declarations
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid=" -o /out/reconcile ./cmd/reconcile && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid=" -o /out/mover ./cmd/mover && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid=" -o /out/drill ./cmd/drill

# Live negative-path drill (cmd/drill), published by CI as its own image
# (nats-jetstream-drill) so the reconciler/mover image is not touched. Build
# with --target drill. Must stay ABOVE the default (last) stage.
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab AS drill
COPY --from=build /out/drill /drill
USER 65532:65532
ENTRYPOINT ["/drill"]

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/reconcile /reconcile
COPY --from=build /out/mover /mover
# The reconciler reads the committed declarations baked into the image, so the
# image digest pins the exact stream/consumer/user set it applies.
COPY --from=build /src/declarations /declarations
USER 65532:65532
