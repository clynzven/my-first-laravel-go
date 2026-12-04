# Lesson 3: Models and Migrations

**Goal:** Create a table with a migration and read it with a model.

New or changed: the `create_tasks_table` migration (your file name has a different date), `models/task.go`, `handlers/tasks/tasks.go`, `database/migrations/migrations.go`, `routes/api.go`, `tests/feature/tasks_test.go`. Your local Postgres must be running. Migrations only go forward: there is no rollback command.

## Commands

Run them in this folder, in order. Start `laravel dev` in a second terminal tab.

```sh
cp .env.example .env
laravel make:migration create_tasks_table --create=tasks
laravel migrate
laravel migrate:status
laravel dev
curl -si http://127.0.0.1:8000/api/tasks -H 'Accept: application/json'
go test ./tests/feature -v -count=1
```

## Your turn

1. Run laravel migrate:status and read the batch column
2. Think about which column method you would use for a notes column
3. Change a test number and watch it fail

## Tested with

Laravel CLI 0.4.0, Go 1.27.4, Postgres on a Mac. Beta software: releases before 1.0 may include breaking changes.
