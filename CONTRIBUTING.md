# Contributing to rubricknit

Thank you for your interest in contributing to `rubricknit`!

## Guidelines

1. Keep the project **zero external dependencies** (Go 1.22+ standard library only).
2. Add unit tests for new rubric rules (`RB001`–`RB007`), prompt/schema compilers, or CLI flags.
3. Verify locally before opening a pull request:

```bash
gofmt -l .
go vet ./...
go test -count=1 -race -cover ./...
./scripts/smoke.sh
```
