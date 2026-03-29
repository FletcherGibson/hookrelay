# Hookrelay

Hookrelay is a small Go backend service for ingesting and tracking webhook events.

It is intentionally small, but serious enough to evolve:
- `POST /events` accepts webhook-style event payloads
- `GET /events` lists accepted events
- `GET /events/{id}` returns one accepted event
- `GET /healthz` and `GET /readyz` support operational checks

The repo is set up from day one to use Orca for feature work:
- deterministic validation lives in [`orca.yaml`](orca.yaml)
- example blueprints live in [`blueprints/`](blueprints/)
- the default developer loop is `make fmt test build`

## Quick Start

```bash
go test ./...
make build
./hookrelay
```

Create an event:

```bash
curl -X POST http://localhost:8080/events \
  -H 'content-type: application/json' \
  -d '{"topic":"user.created","payload":{"id":"u_123","email":"user@example.com"}}'
```

List events:

```bash
curl http://localhost:8080/events
```

## Orca

Deterministic validation:

```bash
agent-orca blueprint run blueprints/service-default-v1.yaml
```

To scaffold a mixed feature workflow:

```bash
agent-orca blueprint init blueprints/feature-change-v1.yaml --template mixed
agent-orca blueprint lint blueprints/feature-change-v1.yaml
```

## Development

```bash
make fmt
make test
make build
make run
```

# push demo
