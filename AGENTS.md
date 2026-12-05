# AGENTS.md

## What this repo is

Personal Go learning roadmap (README is a Russian-language curriculum, not build docs). Code is small practice exercises, not a deployable app. Existing notes and legacy comments are mostly in Russian—preserve them when editing old files unless asked otherwise, **but write all new code comments in English** (following global learning rules).

## Commands

- `go run .` — runs the root demo (`main.go`, the only `main` package).
- `go build ./week01_basics` / `go test ./week01_basics` — verify one package at a time.
- `go build .` — root build passes.

Do **not** use repo-wide `./...` commands to verify work: `go build ./...`, `go vet ./...`, `go test ./...`, and `gofmt ./...` currently fail for pre-existing reasons (see below). Verify only the package you touched.

## Layout

- `main.go` — entrypoint; exercise calls for weeks 1–2 are commented out and are meant to be uncommented one at a time.
- `week01_basics/`, `week02_struct/`, `week03_structures/` — the only directories with real Go code.
- `week04_` … `week18_` — note that directory names end with `_`. Most contain only Markdown notes; the `.go` files in `week08_`–`week18_` are tracked zero-byte placeholders.
- `one a day/` — standalone topic notes only, no code.
- Module is `go-roadmap` (`go.mod`, Go 1.27.1), standard library only, no dependencies, no tests, no Makefile/CI/linter config.

## Gotchas

- Package names do not match folder names: `week01_basics/week1.go` declares `package week1_basics`, and `week02_struct/week2.go` declares `package week2_`. Match the file's existing package, not the directory.
- Repo-wide tooling fails because the zero-byte `.go` placeholders have no `package` clause, and `week03_structures/week3.go` contains incomplete `func () {}` stubs. Don't "fix" unrelated empty files; when adding code to a placeholder, start with a valid `package` declaration.
- The commented import `go-roadmap/week1basics` in `main.go` is stale; the real path is `week01_basics`.
- `week03_structures/week3.go` has intentionally unsolved exercises (functions 1–3 lack signatures). Implement them in place rather than assuming the file is broken.
- The compiled `go-roadmap.exe` is gitignored; don't commit build artifacts.
