FROM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS Build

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
