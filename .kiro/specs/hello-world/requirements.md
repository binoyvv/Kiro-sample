# Requirements: Hello World Go Application

## Overview
A simple Go application that demonstrates the basics of the language and serves as
a starting point for understanding Kiro spec-driven development.

## Requirements

### REQ-1: Greet the User
**As a** developer running the application,
**I want** to see a personalized greeting printed to the terminal,
**So that** I can confirm the application runs correctly.

#### Acceptance Criteria
- The program prints "Hello, World!" to stdout when run without arguments.
- The program accepts an optional `-name` flag to print "Hello, <name>!" instead.
- The output ends with a newline.

### REQ-2: Project Structure
**As a** developer,
**I want** a well-structured Go module,
**So that** the project follows Go conventions and is easy to extend.

#### Acceptance Criteria
- The project is initialized as a Go module (`go.mod` present).
- The module name is `hello-world`.
- The entry point is `main.go` at the project root.

### REQ-3: Build and Run
**As a** developer,
**I want** to build and run the application using standard Go tooling,
**So that** no special setup is required.

#### Acceptance Criteria
- `go run main.go` executes successfully.
- `go build -o hello` produces a binary named `hello`.
- Running `./hello` prints the default greeting.
- Running `./hello -name Kiro` prints "Hello, Kiro!".
