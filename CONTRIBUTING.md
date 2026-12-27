# Contributing

Thanks for your interest in the Go Auto TLS Cert Reloader.

## Setup

- Go 1.20 or newer
- Clone the repo and run `go test ./tlsreload/... -v`

## Process

- Open an issue first for behaviour changes such as SNI support or validation rules.
- Reload safety fixes need a test first, for example a corrupt pair that must keep the old certificate serving.
- Keep dependencies at zero unless there is a strong reason.
- One focused change per pull request, with test output in the description.
