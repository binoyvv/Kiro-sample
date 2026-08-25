# Hello World — Go

A minimal Go CLI application built to demonstrate Kiro spec-driven development.

## Prerequisites

- [Go 1.22+](https://go.dev/dl/)

## Run without building

```bash
go run main.go              # Hello, World!
go run main.go -name Kiro   # Hello, Kiro!
```

## Build a binary

```bash
go build -o hello
./hello                     # Hello, World!
./hello -name Kiro          # Hello, Kiro!
```

## Spec

The full spec for this project lives in `.kiro/specs/hello-world/`:

| File               | Purpose                              |
|--------------------|--------------------------------------|
| `requirements.md`  | User stories and acceptance criteria |
| `design.md`        | Architecture and component design    |
| `tasks.md`         | Implementation task checklist        |
