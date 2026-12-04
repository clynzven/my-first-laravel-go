# Lesson 2: Your First Route

**Goal:** Add routes that answer text, and read a name from the URL.

New or changed: `routes/api.go`, `handlers/greetings/greetings.go`, `tests/feature/routes_test.go`.

## Commands

Run them in this folder, in order. Start `laravel dev` in a second terminal tab.

```sh
cp .env.example .env
laravel dev
curl -si http://127.0.0.1:8000/api/hello
curl -si http://127.0.0.1:8000/api/greet/Ada
laravel route:list
go test ./tests/feature -v -count=1
```

## Your turn

1. Add GET /api/bye that answers "Goodbye World"
2. Add a test for it in tests/feature/routes_test.go
3. Run laravel route:list and find your new route

## Tested with

Laravel CLI 0.4.0, Go 1.27.4, Postgres on a Mac. Beta software: releases before 1.0 may include breaking changes.
