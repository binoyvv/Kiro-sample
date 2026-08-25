# Tasks: Hello World Go Application

## Task List

- [x] **TASK-1** Initialize the Go module
  - `go.mod` created with module name `hello-world` and `go 1.22`

- [x] **TASK-2** Create `main.go`
  - `package main` with `main()` implemented
  - `-name` flag with default `"World"`
  - Greeting printed via `fmt.Printf`

- [ ] **TASK-3** Verify `go run` works *(requires Go to be installed — see README)*
  - Run `go run main.go` → expect `Hello, World!`
  - Run `go run main.go -name Kiro` → expect `Hello, Kiro!`

- [ ] **TASK-4** Build the binary *(requires Go to be installed — see README)*
  - Run `go build -o hello`
  - Run `./hello` → expect `Hello, World!`
  - Run `./hello -name Kiro` → expect `Hello, Kiro!`

- [x] **TASK-5** Write a README
  - `README.md` documents build/run steps and links to the spec

## Acceptance Checklist (maps to Requirements)

| Requirement | Task(s)        | Done?                        |
|-------------|----------------|------------------------------|
| REQ-1       | TASK-2, TASK-3 | Code done; run pending Go install |
| REQ-2       | TASK-1         | ✅                            |
| REQ-3       | TASK-3, TASK-4 | Pending Go install           |
