# Lesson 5: Authentication

**Goal:** Protect routes with an API token and reach them with a Bearer header.

New or changed: the `add_api_token_to_users_table` migration (your file name has a different date), `handlers/apitokens/apitokens.go`, `handlers/users/users.go`, `routes/api.go`, `tests/feature/auth_test.go`.

To try `/api/me` you need a user whose `api_token` holds the SHA-256 hash of your token. Create one with this `psql` command (the token here is `secret-token`):

```sh
psql "postgres://postgres@127.0.0.1/laravel" -c "insert into users (name,email,password,api_token,created_at,updated_at) values ('Ada','ada@example.com','not-used', encode(sha256('secret-token'::bytea),'hex'), now(), now()) on conflict do nothing"
```

## Commands

Run them in this folder, in order. Start `laravel dev` in a second terminal tab.

```sh
cp .env.example .env
laravel make:migration add_api_token_to_users_table --table=users
laravel migrate
laravel dev
curl -si http://127.0.0.1:8000/api/tasks -H 'Accept: application/json'
curl -si http://127.0.0.1:8000/api/me -H 'Authorization: Bearer secret-token'
go test ./tests/feature -v -count=1
```

## Your turn

1. Run laravel route:list and spot the guarded routes
2. Call /api/me with a wrong token. What status do you get?
3. Add a test that a guest cannot create a task

## Tested with

Laravel CLI 0.4.0, Go 1.27.4, Postgres on a Mac. Beta software: releases before 1.0 may include breaking changes.
