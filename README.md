# Go Auto TLS Cert Reloader

![License](https://img.shields.io/badge/license-MIT-blue.svg)

This repository implements a lightweight **Zero-Downtime TLS Cert Reloader** in Go. Production web servers and AI API gateways often suffer downtime when SSL/TLS certificates expire and require a process restart. This utility safely watches certificate files and performs an atomic hot-swap in memory when the files are updated.

> **White-Hat Educational Disclaimer:** This tool is purely for educational backend engineering and DevSecOps demonstration. It complies fully with GitHub's Terms of Service and Community Guidelines. 

## Features
- **Atomic Pointer Swapping:** Uses Go 1.19+ `sync/atomic.Pointer` to ensure that incoming TLS handshakes never read a partially updated certificate.
- **Background Polling:** Monitors the filesystem `ModTime` to detect Let's Encrypt / Certbot renewals without webhooks.
- **Fallback Safety:** If a renewed certificate is corrupt, it logs the error but safely continues serving the old valid certificate.

## Setup & Testing
This project requires Go 1.20+.

```bash
# Run tests
go test ./tlsreload/... -v
```

## License
MIT License. See the `LICENSE` file for details.
