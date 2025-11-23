FROM golang:1.22-alpine AS builder

WORKDIR /build

COPY go.mod main.go ./

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-s -w' -o systemd-restart-api .

FROM quay.io/centos/centos:stream9-minimal

# Install systemd (includes util-linux with nsenter and systemctl)
RUN microdnf install -y systemd && \
    microdnf clean all

WORKDIR /app

COPY --from=builder /build/systemd-restart-api .

EXPOSE 8080

CMD ["/app/systemd-restart-api"]
