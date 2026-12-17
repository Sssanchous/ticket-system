FROM golang:1.25.0-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY config ./config
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /out/notification ./cmd/app

FROM alpine:3.22
ENV XDG_CACHE_HOME=/tmp/.cache
USER 65534:65534
COPY --from=build /out/notification /usr/local/bin/notification
ENTRYPOINT ["/usr/local/bin/notification"]
