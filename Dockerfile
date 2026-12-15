FROM golang:1.25.0-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY config ./config
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /out/ ./cmd/ticket ./cmd/history ./cmd/notification

FROM alpine:3.22 AS runtime
ENV XDG_CACHE_HOME=/tmp/.cache
USER 65534:65534

FROM runtime AS history
COPY --from=build /out/history /usr/local/bin/history
ENTRYPOINT ["/usr/local/bin/history"]

FROM runtime AS notification
COPY --from=build /out/notification /usr/local/bin/notification
ENTRYPOINT ["/usr/local/bin/notification"]

FROM runtime AS ticket
COPY --from=build /out/ticket /usr/local/bin/ticket
ENTRYPOINT ["/usr/local/bin/ticket"]
