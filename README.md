# Go Auto TLS Cert Reloader: Hot Reload Certificates Without Restart

A small Go package that reloads a TLS certificate and key from disk without restarting the server, using the `tls.Config.GetCertificate` callback and an atomic pointer swap.

Full write-up: https://muhammadrauf.com/go-tls-certificate-hot-reload/

## Features

- Loads the initial pair with `tls.LoadX509KeyPair` and fails fast on error
- Polls the certificate file modification time in a background goroutine
- Publishes a new certificate only after the pair parses, so a corrupt or mismatched renewal keeps the old certificate serving
- Lock free reads on every handshake through `atomic.Pointer[tls.Certificate]`
- No third party dependencies, standard library only

## Installation

Requires Go 1.20 or newer, as set in `go.mod`. Clone the repository:

```bash
git clone https://github.com/muhammadrauf786/Go-Auto-TLS-Cert-Reloader.git
cd Go-Auto-TLS-Cert-Reloader
go test ./tlsreload/... -v
```

Note: the module name in `go.mod` is `tls_reloader`, so imports work inside this module or with a replace directive.

## Usage

```go
reloader, err := tlsreload.NewReloader(
    "/etc/letsencrypt/live/example.com/fullchain.pem",
    "/etc/letsencrypt/live/example.com/privkey.pem",
)
if err != nil {
    log.Fatalf("load certificate: %v", err)
}
reloader.Start(time.Minute)
defer reloader.Stop()

server := &http.Server{
    Addr: ":443",
    TLSConfig: &tls.Config{
        MinVersion:     tls.VersionTLS12,
        GetCertificate: reloader.GetCertificateFunc(),
    },
}
log.Fatal(server.ListenAndServeTLS("", ""))
```

Leave `Certificates` empty and pass empty filenames, otherwise Go loads a static copy alongside the callback and non SNI clients can keep receiving the stale certificate.

## Configuration

No configuration file or environment variables. You pass the certificate path, key path, and polling interval in code.

## Testing

```bash
go test ./tlsreload/... -v
```

One test generates a self signed pair, starts the watcher, overwrites both files, and checks a certificate is loaded after reload. It does not assert the serial number changed.

## Limitations

- Only the certificate file modification time is watched, a key only change is missed.
- No expiry, hostname, or chain validation beyond parsing and key matching. An expired pair will be swapped in.
- One certificate for all hostnames, SNI is ignored.
- Calling `Stop` twice panics, `Start` can spawn multiple watchers, and a zero or negative interval panics in `time.NewTicker`.
- Failed reloads retry and log every interval, with no backoff or metrics hook.
- Polling delay is up to one interval. Existing connections are unaffected, only new handshakes see the new certificate.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE). Copyright holder as stated in the LICENSE file.

Maintainer: Muhammad Rauf. Related work: https://muhammadrauf.com/ai-solutions/
