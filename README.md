# dotplus-api

An HTTP wrapper around `dotplus-cli` (generating QR/barcodes from CSV) + basic **API key** protection and **in-memory ring logs** (no DB).

* **Auth (API key):** `Authorization: Bearer <token>` or `X-API-Key: <token>`
* **/health** — always open
* **/render**, **/logs**, **/errors** — closed if `AUTH_ENABLED=true`
* Logs/errors are stored **in the container memory** (ring buffer) and are cleared after restart

---

## Quick start (Docker Compose)

### 1) Configure `.env`

Create `.env` from the example and change the keys:

```bash
cp .env.example .env
```

Example content:

```env
AUTH_ENABLED=true
API_KEYS=danil:CHANGE_ME
```

> `API_KEYS` formats:
>
> * `API_KEYS=danil:token1,robot:token2` (token → user)
> * `API_KEYS=token1,token2` (user will be `key1`, `key2`, ...)

### 2) Build and run

```bash
docker compose up -d --build
```

Check:

```bash
curl -s http://127.0.0.1:18787/health
# {"status":"ok"}
```

### 3) View container logs

```bash
docker compose logs -f dotplus-api
```

Stop:

```bash
docker compose down
```

---

## Ports and external access

By default, bind to localhost:

```env
DOTPLUS_BIND_IP=127.0.0.1
DOTPLUS_PORT=18787
```

To expose externally (e.g., behind a reverse proxy):

```env
DOTPLUS_BIND_IP=0.0.0.0
```

---

## Endpoints

### `GET /health` (no authorization)

Returns:

```json
{"status":"ok"}
```

### `POST /render` (with authorization when `AUTH_ENABLED=true`)

**multipart/form-data**:

* `options` — **required** field, JSON string
* `csv` — **required** file
* `logo` — **optional** file (image/logo)

`options` (minimal set):

```json
{
  "mode": "qr",
  "output": "file",
  "format": "png",
  "cols": 3,
  "rows": 3
}
```

Additional fields (as in `dotplus-cli`):

* QR: `qrSize`, `fontSize`, `fontColor`
* Barcode: `barcodeType`, `width`, `height`, `labelHeight`, `offsetY`, `spacingX`, `spacingY`
* `timeoutSec` — execution timeout for `dotplus-cli`

> CSV format depends on `dotplus-cli`. Tip:
>
> ```bash
> docker compose exec dotplus-api dotplus-cli --help
> ```

### `GET /logs?limit=200` (with authorization when `AUTH_ENABLED=true`)

Latest requests (ring buffer). Limit: 1..2000, default 200.

### `GET /errors?limit=200` (with authorization when `AUTH_ENABLED=true`)

Latest requests with status `>= 400` (ring buffer), including an error text preview.

---

## Authorization (API key)

2 variants are supported:

### Bearer

```bash
curl -H "Authorization: Bearer CHANGE_ME" http://127.0.0.1:18787/logs
```

### X-API-Key

```bash
curl -H "X-API-Key: CHANGE_ME" http://127.0.0.1:18787/logs
```

If `AUTH_ENABLED=false` — **authorization is disabled**, all endpoints are open.

---

## curl examples

> Below we assume:
>
> * `API_KEYS=danil:CHANGE_ME`
> * API listens on `http://127.0.0.1:18787`

### 1) /health (no key)

```bash
curl -s http://127.0.0.1:18787/health
```

### 2) /render without logo (Bearer)

```bash
TOKEN="CHANGE_ME"

curl -X POST "http://127.0.0.1:18787/render" \
  -H "Authorization: Bearer ${TOKEN}" \
  -F 'options={"mode":"qr","output":"file","format":"png","cols":3,"rows":3,"qrSize":200,"fontSize":24,"fontColor":"#000000"}' \
  -F "csv=@./input.csv;type=text/csv" \
  -o a4.png
```

### 3) /render with logo (Bearer)

```bash
TOKEN="CHANGE_ME"

curl -X POST "http://127.0.0.1:18787/render" \
  -H "Authorization: Bearer ${TOKEN}" \
  -F 'options={"mode":"qr","output":"file","format":"png","cols":3,"rows":3,"qrSize":200,"fontSize":24,"fontColor":"#000000"}' \
  -F "csv=@./input.csv;type=text/csv" \
  -F "logo=@./logo.png;type=image/png" \
  -o a4.png
```

### 4) /logs and /errors

```bash
curl -s -H "X-API-Key: CHANGE_ME" "http://127.0.0.1:18787/logs?limit=50" | jq
curl -s -H "X-API-Key: CHANGE_ME" "http://127.0.0.1:18787/errors?limit=50" | jq
```

---

## Typical response codes

* `200` — ok
* `400` — bad parameters (`options` missing/not json, etc.)
* `401` — unauthorized (missing/invalid key)
* `413` — request too large (`MAX_UPLOAD_MB`)
* `429` — server busy (`MAX_CONCURRENCY` exceeded)
* `500` — `dotplus-cli` error or result generation error

---

## Environment variables

* `DOTPLUS_BIND_IP` — IP for the host port (default `127.0.0.1`)
* `DOTPLUS_PORT` — host port (default `18787`)
* `MAX_UPLOAD_MB` — multipart size limit (default `50`)
* `MAX_CONCURRENCY` — parallel /render (default `2`)
* `DOTPLUS_BIN` — path to `dotplus-cli` inside the container (`/usr/local/bin/dotplus-cli`)

**Auth:**

* `AUTH_ENABLED` — `true/false`
* `API_KEYS` — list of keys (see formats above)

**In-memory logs (no DB):**

* `LOG_CAPACITY` — request ring buffer size (default `500`)
* `ERROR_CAPACITY` — error ring buffer size (default `200`)

**Proxy:**

* `TRUST_PROXY_HEADERS` — if `true`, IP is taken from `X-Forwarded-For`/`X-Real-IP`.
  Enable only if you trust the reverse proxy.

---

## Diagnostics

Check `dotplus-cli` availability inside the container:

```bash
docker compose exec dotplus-api dotplus-cli --help | head
```

View the container environment:

```bash
docker compose exec dotplus-api sh -lc 'env | sort'
```

If you often see `429 too busy` — increase:

```env
MAX_CONCURRENCY=4
```

If you hit `413` — increase:

```env
MAX_UPLOAD_MB=100
```

---

## Security

* Do not expose the service externally without auth.
* If you enable `DOTPLUS_BIND_IP=0.0.0.0` — be sure to keep `AUTH_ENABLED=true` and proper tokens.
* Enable `TRUST_PROXY_HEADERS=true` only behind a trusted proxy, otherwise the IP can be spoofed.

---

## Quick run

```bash
cp .env.example .env
# edit .env (set API_KEYS)
docker compose up -d --build
curl http://127.0.0.1:18787/health
docker compose logs -f dotplus-api
docker compose down
```
