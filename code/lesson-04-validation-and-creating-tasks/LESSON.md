# Lesson 4: Validation and Creating Tasks

**Goal:** Create a task from JSON, and refuse bad input with a clear 422 answer.

New or changed: `handlers/tasks/tasks.go` (`NewTask`, `Rules`, `Store`), `routes/api.go`, `tests/feature/validation_test.go`.

## Commands

Run them in this folder, in order. Start `laravel dev` in a second terminal tab.

```sh
cp .env.example .env
laravel migrate
laravel dev
curl -si -X POST http://127.0.0.1:8000/api/tasks -H 'Accept: application/json' -H 'Content-Type: application/json' -d '{"title":"Write lesson four"}'
curl -si -X POST http://127.0.0.1:8000/api/tasks -H 'Accept: application/json' -H 'Content-Type: application/json' -d '{}'
go test ./tests/feature -v -count=1
```

## Your turn

1. Add rule.Min(3) to the title rules
2. Add a test that a two-letter title is rejected
3. Create a task with curl and list it

## Tested with

Laravel CLI 0.4.0, Go 1.27.4, Postgres on a Mac. Beta software: releases before 1.0 may include breaking changes.
