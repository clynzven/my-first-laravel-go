# Laravel for Go: Build a Task API

Code for the **Laravel for Go** video course by ClynzVen Code Academy: one intro video (lesson 0, no code) and six small lessons that build a Task API with routes, a Postgres model, validation, token auth, tests and one binary to deploy.

> **Beta.** Laravel for Go is a beta framework: releases before 1.0 may include breaking changes. Everything here was tested with Laravel CLI 0.4.0 and Go 1.27.4.

## Lessons

| # | Lesson | Folder |
|---|--------|--------|
| 0 | What is Laravel for Go? (no code) | |
| 1 | Hello, Laravel Go | [`code/lesson-01-hello-laravel-go`](code/lesson-01-hello-laravel-go) |
| 2 | Your First Route | [`code/lesson-02-your-first-route`](code/lesson-02-your-first-route) |
| 3 | Models and Migrations | [`code/lesson-03-models-and-migrations`](code/lesson-03-models-and-migrations) |
| 4 | Validation and Creating Tasks | [`code/lesson-04-validation-and-creating-tasks`](code/lesson-04-validation-and-creating-tasks) |
| 5 | Authentication | [`code/lesson-05-authentication`](code/lesson-05-authentication) |
| 6 | Tests and Deploy | [`code/lesson-06-tests-and-deploy`](code/lesson-06-tests-and-deploy) |

Each folder is the whole app **at the end of that lesson**, so you can compare any two lessons with `diff -ru code/lesson-02-your-first-route code/lesson-03-models-and-migrations`. Each folder has a `LESSON.md` with the commands and three small exercises.

## What you need

- Go 1.27 or later, Node LTS and Git
- A local Postgres database (the app's `.env` points at `postgres://postgres@127.0.0.1/laravel`; use a Postgres user you really have)
- The Laravel CLI: see the Laravel for Go docs for how to install it

## How to use a lesson folder

```sh
cd code/lesson-03-models-and-migrations
cp .env.example .env
laravel migrate
go test ./tests/feature
laravel dev
```

## Licence

The course material and our additions are MIT (see `LICENSE`). The app files come from the `laravel new --go` template, which is MIT, Copyright (c) Laravel Holdings Inc. (see `LICENSE.md` in each lesson folder).

Tech logos in the videos and thumbnails: Devicon (MIT); trademarks belong to their owners.
