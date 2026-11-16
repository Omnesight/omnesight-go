# Contributing to Omnesight Go SDK

Thank you for your interest in contributing to the Omnesight Go SDK!

## Development Setup

1. **Clone the repository:**
   ```bash
   git clone https://github.com/Omnesight/omnesight-go.git
   cd omnesight-go
   ```

2. **Ensure Go 1.21+ is installed:**
   ```bash
   go version
   ```

3. **Run tests:**
   ```bash
   go test ./... -v
   ```

4. **Run linter:**
   ```bash
   go vet ./...
   ```

## Guidelines

- **Zero external dependencies** — only Go standard library is used.
- All public types and functions must have godoc comments.
- Tests must use sandbox mode (no network required).
- Follow standard Go conventions (`gofmt`, `go vet`).
- Keep backward compatibility within major versions.

## Pull Request Process

1. Fork the repository and create a feature branch.
2. Write tests for new functionality.
3. Ensure all tests pass: `go test ./... -v`
4. Ensure code is formatted: `gofmt -w .`
5. Submit a pull request using the provided template.

## Code of Conduct

Be respectful, constructive, and professional in all interactions.
