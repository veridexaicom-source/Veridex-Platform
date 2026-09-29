# Base images pinned by digest (golang:1.26-alpine = go1.26.8,
# gcr.io/distroless/static-debian12:nonroot) so a rebuild of the same commit
# uses the same toolchain and runtime.
FROM golang@sha256:8ac98ca534ac3f51e1f420a1dd2c15e74c75cfa0f23f3ad27eb5d7236c349a0c AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
ARG VERSION=dev
ARG BUILD_TIME=unknown
# -mod=readonly: the build uses exactly go.mod/go.sum as committed. (The
# source platform ran `go mod tidy` here, which could change dependencies
# at build time.) -trimpath strips local paths for reproducible binaries.
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -trimpath -ldflags="-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME} -w -s" -o /app/server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -trimpath -ldflags="-w -s" -o /app/migrate ./cmd/migrate
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -trimpath -ldflags="-w -s" -o /app/auditworm ./cmd/auditworm

FROM gcr.io/distroless/static-debian12@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
WORKDIR /app
COPY --from=builder /app/server /app/server
COPY --from=builder /app/migrate /app/migrate
COPY --from=builder /app/auditworm /app/auditworm
COPY --from=builder /app/migrations /app/migrations
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/server"]
