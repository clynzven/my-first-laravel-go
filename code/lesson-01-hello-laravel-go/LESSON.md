# Lesson 1: Hello, Laravel Go

**Goal:** Create and run your first Laravel for Go app, and find your way around the files.

New or changed: `routes/api.go` (the `/version` route), `tests/feature/api_test.go`. Most files come from the `laravel new example-app-go --go` template.

## Commands

Run them in this folder, in order. Start `laravel dev` in a second terminal tab.

```sh
cp .env.example .env
laravel route:list
go test ./tests/feature -v -count=1
laravel dev
curl -si http://127.0.0.1:8000/api/version
```

## Your turn

1. Run laravel route:list. Which route has no name?
2. Open routes/api.go. Find the /version route
3. Run go test ./tests/feature. Do all tests pass?

## Tested with

Laravel CLI 0.4.0, Go 1.27.4, Postgres on a Mac. Beta software: releases before 1.0 may include breaking changes.
