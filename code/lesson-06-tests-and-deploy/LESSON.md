# Lesson 6: Tests and Deploy

**Goal:** Test the whole app, build it into one binary, and check that it is up.

New or changed: `tests/feature/finish_test.go`. Mostly commands: checks, one build, a health check.

On a real server run `./app migrate --force`. `npm run build` needs `npm ci` first on a fresh checkout.

## Commands

Run them in this folder, in order. Start `laravel dev` in a second terminal tab.

```sh
cp .env.example .env
go test ./... -race -count=1
go vet ./...
gofmt -l .
npm run build
go build -o app .
./app migrate:status
laravel dev
curl -si http://127.0.0.1:8000/up
```

## Your turn

1. Run go test ./... -race on your own app
2. Run ./app migrate:status
3. Call /up and read the answer

## Tested with

Laravel CLI 0.4.0, Go 1.27.4, Postgres on a Mac. Beta software: releases before 1.0 may include breaking changes.
