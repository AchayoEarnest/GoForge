FROM golang:1.24-bookworm
ENV CGO_ENABLED=0 GOCACHE=/gocache GOTOOLCHAIN=local
# Prewarm the standard library so student builds are fast and offline.
RUN go build std
USER 65534:65534
