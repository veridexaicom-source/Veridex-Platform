# G14-C1..C4 test worker. Both stages are digest-pinned (the same digests as
# tools/gate14-temporal-worker, resolved 2026-09-23); the tag is kept only
# for readability. Build context: this directory.
FROM golang:1.26.4-alpine3.22@sha256:727cfc3c40be55cd1bc9a4a059406b28a059857e3be752aa9d09531e12c20c56 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid=" -o /out/gate14-data-worker .

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/gate14-data-worker /gate14-data-worker
# distroless "nonroot": uid/gid 65532; the harness's Job spec asserts the same numerically.
USER 65532:65532
ENTRYPOINT ["/gate14-data-worker"]
