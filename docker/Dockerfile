FROM --platform=$BUILDPLATFORM golang:1.27 AS builder

WORKDIR /build

ARG GOPROXY
ENV GOPROXY=$GOPROXY

COPY go.mod go.sum ./
RUN go mod download

COPY ./ ./
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o smcr cmd/smcr/smcr.go

FROM alpine:latest
RUN apk add --no-cache tzdata  # so TZ environment works
WORKDIR /app
COPY --from=builder /build/smcr /app/smcr

ENTRYPOINT ["/app/smcr"]
CMD ["/app/smcr", "-c", "config.yml"]
