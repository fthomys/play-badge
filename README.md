# play-badge

Tiny Go HTTP server that renders shields.io-style SVG badges showing the current version of an Android app on Google Play.

Stdlib only. No dependencies.

## Run

```sh
go run .
# LISTEN_ADDR=:9000 go run .
```

Server listens on `:8080` by default.

## Endpoint

```
GET /badge?package=<package_name>
```

Returns `image/svg+xml` with a `Cache-Control: public, max-age=<CACHE_TTL_WEB>` header. Sets `X-Cache: HIT|MISS` so you can verify the in-memory LRU is doing its job.

### Example

```
http://localhost:8080/badge?package=me.diamondforge.tokn
```

## Embed

Markdown:

```md
![Play Store](https://localhost/badge?package=me.diamondforge.tokn)
```

HTML:

```html
<img src="https://localhost/badge?package=me.diamondforge.tokn" alt="Play Store version">
```

## Configuration

All knobs are env vars. None are required.

| Variable | Default | Description |
|---|---|---|
| `LISTEN_ADDR` | `:8080` | Address the HTTP server binds to. |
| `CACHE_SIZE` | `10MB` | In-memory LRU budget. Accepts `B`, `KB`, `MB`, `GB` or bare bytes. |
| `CACHE_TTL` | `1h` | TTL for successful lookups. Go duration (`30m`, `2h`, `1h30m`). |
| `CACHE_TTL_ERR` | `5m` | TTL for `not found` / `error` responses. Shorter on purpose, to recover from transient failures. |
| `CACHE_TTL_WEB` | `1h` | Translates to `Cache-Control: public, max-age=<seconds>` on responses. |
| `UPSTREAM_TIMEOUT` | `10s` | Timeout for the Play Store HTTP fetch. |
| `USER_AGENT` | Chrome desktop | User-Agent sent to play.google.com. Override if Google ever filters by UA. |
| `ENABLE_IP_LOGGING` | `true` | When `false`, client IPs are logged as `-` (GDPR-friendly). |
| `QUIET_HEALTHZ` | `false` | When `true`, suppresses access logs for `/healthz`. |

## Docker

```sh
docker build -t play-badge .
docker run --rm -p 8080:8080 play-badge
```

With config:

```sh
docker run --rm -p 8080:8080 \
  -e CACHE_SIZE=50MB \
  -e CACHE_TTL=30m \
  -e CACHE_TTL_WEB=10m \
  -e ENABLE_IP_LOGGING=false \
  -e QUIET_HEALTHZ=true \
  play-badge
```

Or directly via Go without Docker:

```sh
go run .
LISTEN_ADDR=:9000 CACHE_SIZE=20MB go run .
```

## How it works

1. Fetches `https://play.google.com/store/apps/details?id=<package>&hl=en&gl=US`
2. Scans the HTML for the version string using a few patterns:
   - `itemprop="softwareVersion"`
   - inline JSON `"version":"…"`
   - the `[[["<version>"]]]` array pattern in the page bundle
3. Renders a SVG badge
