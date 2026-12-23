---
title: Logging Compliance
applyTo: "**/*.go"
description: "Use when: checking for violations of Logging and Output rules in Go source code, auditing structured logging compliance, scanning for improper logging or output patterns"
---

# Logging and Output Compliance

Apply the project logging and output rules consistently to all Go source files.
Read the repository instructions before checking or changing code, and use the
current rules as the source of truth.


## Logging

Use `log/slog` for logging and HTTP request logging.

* Allowed: `slog.Debug()`, `slog.Info()`, `slog.Warn()`, and `slog.Error()`.
* Do not import or use the standard `log` package.
* Do not use `fmt.Print*()` for logging.
* Do not use third-party logging packages such as `logrus`, `zap`, or `zerolog`.
* Use the existing HTTP verbose middleware for request logging.


## Other Output

Use `fmt` for user-facing or command-line output that is not logging.

* Allowed: `fmt.Print()`, `fmt.Printf()`, and `fmt.Println()`.
* Do not use the built-in `print()` or `println()` functions.
* Do not use `log.*()` for command output.


## Compliance Checks

Report rather than fix violations. Do not modify source code.

Only inspect Go source files. By default, ignore `*_test.go` files unless the user
explicitly asks to include tests. Focus on:

* `main.go`
* `/cmd/`
* `/internal/`
* `/api/`

Check for:

* Imports of `"log"` instead of `"log/slog"`.
* Calls to `log.Print*()`, `log.Fatal*()`, or `log.Panic*()`.
* Calls to built-in `print()` or `println()`.
* Imports of third-party logging packages.
* HTTP request logging that bypasses `internal/http/verbose.go`.

Confirm each candidate in context before reporting it. Ignore names in comments,
strings, documentation, or unrelated API references.


## Report Format

Use this structure:

```markdown
# Logging and Output Compliance Report

**Summary:** X violations found across Y files

## Critical

- `path/file.go:10` - `log.Print("message")`
  - Use `slog.Info()` or `slog.Debug()` instead.

## Minor

- `path/file.go:45` - `println("message")`
  - Use `fmt.Println()` or structured logging as appropriate.

## No Violations

No Go source files contain logging or output violations.
```

Include the exact violating statement and a concise compliant replacement.
Prioritize logging-library violations over built-in output functions.
