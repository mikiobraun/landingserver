# landingserver

Minimal Go server for landing pages with a waitlist signup endpoint. No dependencies beyond the standard library.

## What it does

- Serves static files (HTML, images, etc.) from a directory
- `POST /api/waitlist` — accepts `{"email": "..."}`, appends to a log file

## Environment variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `5000` | Listen port |
| `WAITLIST_FILE` | `waitlist.log` | Path to the waitlist log file |
| `STATIC_DIR` | `.` | Directory to serve static files from |

## Usage

### Standalone

```bash
go install github.com/mikiobraun/landingserver@latest
cd /path/to/your/static/files
landingserver
```

### Docker (recommended)

Use `go install` in a multi-stage build. Your project only needs static files and this Dockerfile:

```dockerfile
FROM golang:1.21-alpine AS builder
RUN go install github.com/mikiobraun/landingserver@latest

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /go/bin/landingserver ./server
COPY *.html favicon.svg hero.png ./
EXPOSE 5000
CMD ["./server"]
```

### Waitlist API

```bash
curl -X POST http://localhost:5000/api/waitlist \
  -H 'Content-Type: application/json' \
  -d '{"email": "you@example.com"}'
```

Entries are appended as `timestamp\temail` lines to the waitlist file.

## License

MIT
