# cloudflareddns

A lightweight Dynamic DNS updater for Cloudflare. Runs in a Docker container, periodically checks your public IP, and updates Cloudflare DNS A/AAAA records when the IP changes.

## Quick Start

```bash
docker run -d \
  --name cloudflareddns \
  -e CLOUDFLARE_API_TOKEN="your-api-token" \
  -e ZONE_ID="your-zone-id" \
  -e RECORD_NAMES="home.example.com" \
  cloudflareddns:latest
```

## Environment Variables

| Variable             | Required | Default                       | Description |
|----------------------|----------|-------------------------------|-------------|
| `CLOUDFLARE_API_TOKEN` | **yes** | —                             | Cloudflare API token with **DNS:Edit** permission on the zone. |
| `ZONE_ID`            | **yes** | —                             | Cloudflare zone ID for your domain. |
| `RECORD_NAMES`       | **yes** | —                             | Comma-separated DNS record names to keep updated. Example: `home.example.com,nas.example.com`. |
| `RECORD_TYPE`        | no       | `A`                           | DNS record type: `A`, `AAAA`, or `A,AAAA` (dual-stack — creates both an A and AAAA record for each name). |
| `INTERVAL`           | no       | `30m`                         | How often to check and update. Go duration format: `5m`, `1h`, `30s`, etc. |
| `IP_PROVIDER`        | no       | `https://api64.ipify.org`     | URL of a service that returns your public IP as plain text. Use `https://api.ipify.org` for IPv4-only, or `https://api64.ipify.org` for dual-stack (returns both IPv4 and IPv6). |

## Docker Compose

```yaml
version: "3.8"
services:
  cloudflareddns:
    image: cloudflareddns:latest
    restart: unless-stopped
    environment:
      CLOUDFLARE_API_TOKEN: "your-api-token"
      ZONE_ID: "your-zone-id"
      RECORD_NAMES: "home.example.com,nas.example.com"
      RECORD_TYPE: "A,AAAA"
      INTERVAL: "30m"
```

## Using an env file (recommended for security)

Create a `.env` file (add it to `.gitignore`):

```
CLOUDFLARE_API_TOKEN=your-api-token
ZONE_ID=your-zone-id
RECORD_NAMES=home.example.com
```

Then run:

```bash
docker run -d --name cloudflareddns --env-file .env cloudflareddns:latest
```

## How to get a Cloudflare API Token

1. Go to the [Cloudflare Dashboard](https://dash.cloudflare.com/).
2. Click your profile icon → **My Profile**.
3. Select **API Tokens** from the left sidebar.
4. Click **Create Token**.
5. Use the **"Edit zone DNS"** template, or create a custom token with:
   - **Permission:** Zone — DNS — Edit
   - **Zone Resources:** Include — Specific zone — your domain
6. Copy the token (it is shown only once).

## How to find your Zone ID

1. Go to the [Cloudflare Dashboard](https://dash.cloudflare.com/).
2. Select your domain.
3. Scroll down on the **Overview** page — the **Zone ID** is listed in the right sidebar under "API".

## Building from source

```bash
docker build -t cloudflareddns:latest .
```

Or build and run locally (requires Go 1.22+):

```bash
export CLOUDFLARE_API_TOKEN="your-token"
export ZONE_ID="your-zone-id"
export RECORD_NAMES="home.example.com"
go run .
```

## Logging

The application writes structured JSON logs to stderr, including:
- Configuration on startup
- Public IP fetched each iteration
- DNS record status (no update / updated / created)
- Errors with context

Example log output:

```json
{"time":"2025-01-01T12:00:00Z","level":"INFO","msg":"starting iteration"}
{"time":"2025-01-01T12:00:01Z","level":"INFO","msg":"fetched public IP","ip":"1.2.3.4"}
{"time":"2025-01-01T12:00:02Z","level":"INFO","msg":"no update needed","record":"home.example.com","type":"A","ip":"1.2.3.4"}
{"time":"2025-01-01T12:00:02Z","level":"INFO","msg":"iteration complete, sleeping","interval":"30m0s"}
```

## Graceful Shutdown

The application traps `SIGINT` and `SIGTERM`. On receiving either signal it:
1. Completes the current iteration (finishes in-flight API calls).
2. Logs the shutdown event.
3. Exits cleanly with code 0.

## License

MIT
