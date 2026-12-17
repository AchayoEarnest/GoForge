# Builds the api and worker images (no third-party Go modules).
FROM golang:1.24-bookworm AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
COPY database ./database
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api && CGO_ENABLED=0 go build -o /out/worker ./cmd/worker

FROM debian:bookworm-slim AS api
COPY --from=build /out/api /usr/local/bin/api
USER 65534:65534
CMD ["api"]

# The worker drives Docker through the mounted socket, so it is highly privileged.
FROM docker:29-cli AS worker
COPY --from=build /out/worker /usr/local/bin/worker
CMD ["worker"]
