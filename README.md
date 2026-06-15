# Sync Dock CLI

Go client for Sync Dock.

## Run

```sh
go run ./cmd/syncdock help
```

## Configuration

- `SYNCDOCK_SERVER_URL`, default `http://localhost:8080`
- `SYNCDOCK_DEVICE_TOKEN`, required for authenticated commands

## Commands

```sh
go run ./cmd/syncdock register \
  --email user@example.com \
  --password 'correct horse battery staple' \
  --device-name Laptop \
  --device-platform darwin

go run ./cmd/syncdock device current

go run ./cmd/syncdock folder create --name Documents
```

## Test

```sh
go test ./...
```
