# Private operator image. Base content is pinned; apk repositories remain a
# supply-chain input, so complete OCI layer reproducibility is not claimed.
FROM golang:1.26.11-alpine@sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab AS builder
RUN apk add --no-cache gcc musl-dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd/ ./cmd/
COPY pkg/ ./pkg/
RUN CGO_ENABLED=1 GOOS=linux go build -trimpath -buildvcs=false -o /adrenochain ./cmd/gochain
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -buildvcs=false -o /devnet-txwork ./cmd/devnet-txwork
FROM alpine@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf
RUN apk add --no-cache ca-certificates && adduser -D -u 1000 adrenochain && mkdir /state && chown adrenochain /state
COPY --from=builder /adrenochain /usr/local/bin/adrenochain
COPY --from=builder /devnet-txwork /usr/local/bin/devnet-txwork
USER 1000:1000
WORKDIR /state
# Loopback defaults; no published port, remote service or mining by default.
ENTRYPOINT ["/usr/local/bin/adrenochain"]
CMD ["--data-dir","/state","--listen-ip","127.0.0.1","--no-discovery","--network","devnet","--control","127.0.0.1:18080"]
