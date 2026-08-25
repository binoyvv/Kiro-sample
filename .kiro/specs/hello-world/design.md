# Design: Hello World Go Application

## Architecture

This is a single-package CLI application. There are no external dependencies.

```
hello-world/
├── go.mod        # Module definition
├── main.go       # Entry point — flag parsing + greeting logic
└── README.md     # Usage instructions
```

## Component Design

### `main.go`

The entire application lives in `package main`.

**Responsibilities:**
1. Parse the optional `-name` CLI flag (default: `"World"`).
2. Format the greeting string: `"Hello, <name>!"`.
3. Print the greeting to `os.Stdout`.

**Pseudocode:**
```
name = flag.String("name", "World", "Name to greet")
flag.Parse()
fmt.Printf("Hello, %s!\n", *name)
```

## Data Flow

```
CLI args ──► flag.Parse() ──► greeting string ──► fmt.Printf ──► stdout
```

## Error Handling

The `flag` package handles invalid flags automatically and prints usage to stderr,
so no additional error handling is needed for this scope.

## Build Targets

| Command                  | Output                    |
|--------------------------|---------------------------|
| `go run main.go`         | Runs in place             |
| `go build -o hello`      | Binary: `./hello`         |
| `go build -o hello -ldflags="-s -w"` | Stripped binary |
