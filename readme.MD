<div align="center">

# Structura (Go)

**Scaffold production-ready Go services in one command.**

[![Go Reference](https://pkg.go.dev/badge/github.com/ShyamSundhar1411/structura-go.svg)](https://pkg.go.dev/github.com/ShyamSundhar1411/structura-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/ShyamSundhar1411/structura-go)](https://goreportcard.com/report/github.com/ShyamSundhar1411/structura-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

</div>

---

## Why

Every new Go service starts with the same setup: folder layout, router wiring, config loading,
`.env` handling, the same handful of dependencies. Doing it by hand is slow and drifts between
projects.

Structura generates the whole skeleton in one command, using the architecture pattern and web
framework you pick.

> Also available for Python — see [structura-py](https://github.com/ShyamSundhar1411/structura-py).

## Features

- **Four architecture patterns** — MVC, MVC-API, MVCS, and Hexagonal
- **Four web frameworks** — Gin, Echo, Fiber, and Chi
- **Dependency installation** — runs `go get` for the framework and common libraries (`viper`, `logrus`, and others)
- **Embedded YAML templates** — shipped in the binary via `go:embed`, so there's nothing to download at runtime
- **Boilerplate generation** — creates files like `env.go` and `.env` as part of the scaffold
- **Cross-platform** — Windows, macOS, and Linux

## Install

```bash
go install github.com/ShyamSundhar1411/structura-go@latest
```

Requires Go 1.18 or newer.

## Usage

**Create a new project**

```bash
structura-go init myproject --framework gin
```

Swap in `echo`, `fiber`, or `chi` as needed.

**Pick an architecture**

```bash
structura-go init myproject --framework gin --architecture hexagonal
```

**Other commands**

```bash
structura-go list       # show available architectures and frameworks
structura-go version    # print the version
structura-go --help     # full flag reference
```

## Architecture patterns

| Pattern | Best for |
|---|---|
| **MVC** | Conventional web apps with a view layer |
| **MVC-API** | REST APIs with no views |
| **MVCS** | Services that need a distinct business-logic layer |
| **Hexagonal** | Domain-centric designs isolating business rules from adapters |

## Project layout

```
.
├── main.go
├── cmd/                    # Cobra commands: root, init, list, version
└── domain/
    ├── types.go            # Project and template types
    ├── initUtils.go        # Scaffolding logic
    ├── dependencyUtils.go  # go get orchestration
    ├── fileUtils.go        # File and directory creation
    ├── promptUtils.go      # Interactive prompts
    ├── embed.go            # go:embed template filesystem
    └── templates/          # YAML architecture + framework definitions
```

## Built with

Go · [Cobra](https://github.com/spf13/cobra) · `go:embed` · YAML templates

## Contributing

Issues and pull requests welcome. New frameworks and architectures are defined as YAML templates
in `domain/templates/`, which makes them a straightforward first contribution.

## License

MIT — see [LICENSE](LICENSE).
