# sms-fake

A stand-in for an SMS gateway in local development: it takes messages over HTTP, keeps them and shows them on a page. Nothing is sent to anyone and nothing is paid for.

**Local development only: anyone who can open it reads every message.**

## Run

```yaml
services:
  sms-fake:
    image: ghcr.io/arseniisychovua/sms-fake:1.0.0
    ports:
      - "127.0.0.1:8082:8082"
```

It listens on port 8082 and has no settings. Open http://localhost:8082: the newest message comes first, the page refreshes itself.

## API

| Request | What |
|---|---|
| `POST /messages` | takes a message, `{"to": "+380501110001", "text": "Hello"}`; answers `201`, or `400` when the number or the text is missing |
| `GET /messages` | all the messages, the oldest first: `[{"to": "…", "text": "…", "at": "2026-01-02T15:04:05Z"}]` |
| `DELETE /messages` | forgets them; answers `204` |

The messages are kept in memory only: a restart forgets them. The format is its own and copies no real provider. The number is not checked.

In a test, `DELETE` the messages first, then read what your application has sent with `GET`.

## Develop

```bash
go vet ./... && go test ./...
```

No dependencies besides the standard library. A tag `v1.2.3` builds and publishes the image `1.2.3` for amd64 and arm64 (`.github/workflows/image.yaml`).
