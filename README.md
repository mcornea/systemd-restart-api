# Systemd Restart API

A lightweight REST API for remotely restarting systemd services with basic authentication. Built with Go and designed to run in a container on the same host as the services it manages.

## Features

- Simple REST API with single endpoint: `POST /restart/{service}`
- HTTP Basic Authentication
- Service name validation to prevent command injection
- Health check endpoint
- Minimal CentOS Stream 9 based container
- Uses nsenter to control host systemd from container

## Building the Container

```bash
podman build -t quay.io/mcornea/systemd-restart-api .
```

## Running with Podman

The container needs privileged access, host PID namespace, and /proc mounted to control systemd services via nsenter.

### Basic Example

```bash
podman run -d \
  --name systemd-restart-api \
  --privileged \
  --pid=host \
  -v /proc:/proc \
  -p 8080:8080 \
  -e API_PASSWORD="your-secure-password" \
  quay.io/mcornea/systemd-restart-api
```

### With Custom Configuration

```bash
podman run -d \
  --name systemd-restart-api \
  --privileged \
  --pid=host \
  -v /proc:/proc \
  -p 8080:8080 \
  -e API_PORT="8080" \
  -e API_USERNAME="admin" \
  -e API_PASSWORD="your-secure-password" \
  quay.io/mcornea/systemd-restart-api
```

### Running as Systemd Service

Create `/etc/systemd/system/systemd-restart-api.service`:

```ini
[Unit]
Description=Systemd Restart API Container
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
Restart=always
RestartSec=10
Environment="API_PASSWORD=your-secure-password"
ExecStartPre=-/usr/bin/podman stop systemd-restart-api
ExecStartPre=-/usr/bin/podman rm systemd-restart-api
ExecStart=/usr/bin/podman run \
  --name systemd-restart-api \
  --privileged \
  --pid=host \
  -v /proc:/proc \
  -p 8080:8080 \
  -e API_PASSWORD=${API_PASSWORD} \
  quay.io/mcornea/systemd-restart-api
ExecStop=/usr/bin/podman stop systemd-restart-api

[Install]
WantedBy=multi-user.target
```

Enable and start:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now systemd-restart-api.service
```

## Environment Variables

| Variable | Default | Required | Description |
|----------|---------|----------|-------------|
| `API_PORT` | `8080` | No | Port the API listens on |
| `API_USERNAME` | `admin` | No | Basic auth username |
| `API_PASSWORD` | - | **Yes** | Basic auth password |

## API Usage

### Restart a Service

```bash
curl -X POST \
  -u admin:your-password \
  http://localhost:8080/restart/jellyfin
```

### Health Check

```bash
curl http://localhost:8080/health
```

## Security Considerations

- The container runs with `--privileged` flag and has access to host systemd via nsenter
- Service names are validated with regex to prevent command injection
- Always use HTTPS in production (reverse proxy recommended)
- Use strong passwords for basic authentication
- Consider firewall rules to restrict access to trusted networks

## Troubleshooting

### Container can't restart services

Ensure the container has:
- `--privileged` flag
- Host PID namespace: `--pid=host`
- /proc mounted: `-v /proc:/proc`

### Permission denied errors

The host's systemd may require additional permissions. Check systemd logs:

```bash
sudo journalctl -u systemd-restart-api.service -f
```

### Testing locally

Build and run the API:

```bash
podman build -t quay.io/mcornea/systemd-restart-api .
podman run --rm --privileged \
  --pid=host \
  -v /proc:/proc \
  -p 8080:8080 \
  -e API_PASSWORD="test123" \
  quay.io/mcornea/systemd-restart-api
```

Test restart:

```bash
curl -X POST -u admin:test123 http://localhost:8080/restart/jellyfin
```
