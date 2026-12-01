# syntax=docker/dockerfile:1
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/statusmotd-agent ./cmd/statusmotd-agent

FROM alpine:3.22
RUN apk add --no-cache ca-certificates iptables
COPY --from=build /out/statusmotd-agent /usr/local/bin/statusmotd-agent
ENTRYPOINT ["/usr/local/bin/statusmotd-agent"]
HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=3 CMD ["/usr/local/bin/statusmotd-agent", "healthcheck"]

