FROM golang:1.27.5-bookworm AS Build

RUN mkdir /build
COPY . /build
WORKDIR /build

RUN CGO_ENABLED=0 go build -o calendarsync ./cmd/calendarsync

FROM scratch

VOLUME /etc/calendarsync
COPY --from=Build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=Build /build/calendarsync /app/
WORKDIR /app

ENTRYPOINT ["./calendarsync", "--config", "/etc/calendarsync/sync.yaml", "--port", "8085"]
