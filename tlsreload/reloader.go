package tlsreload

import (
	"crypto/tls"
	"log"
	"os"
	"sync/atomic"
	"time"
)

// Reloader manages the automatic reloading of TLS certificates.
type Reloader struct {
	certFile     string
	keyFile      string
	cert         atomic.Pointer[tls.Certificate]
	lastModified time.Time
	stopChan     chan struct{}
}

// NewReloader creates a new Reloader and loads the initial certificate.
func NewReloader(certFile, keyFile string) (*Reloader, error) {
	r := &Reloader{
		certFile: certFile,
		keyFile:  keyFile,
		stopChan: make(chan struct{}),
	}
	
	if err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

// load parses and atomically swaps the certificate.
func (r *Reloader) load() error {
	stat, err := os.Stat(r.certFile)
	if err != nil {
		return err
	}
	
	cert, err := tls.LoadX509KeyPair(r.certFile, r.keyFile)
	if err != nil {
		return err
	}

	r.cert.Store(&cert)
	r.lastModified = stat.ModTime()
	return nil
}

// Start watching the certificate file for changes.
func (r *Reloader) Start(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				stat, err := os.Stat(r.certFile)
				if err != nil {
					continue // file might be temporarily unreadable
				}
				if stat.ModTime().After(r.lastModified) {
					if err := r.load(); err != nil {
						log.Printf("Failed to reload TLS cert: %v", err)
					} else {
						log.Println("Successfully reloaded TLS certificate.")
					}
				}
			case <-r.stopChan:
				return
			}
		}
	}()
}

// Stop stops the background watcher.
func (r *Reloader) Stop() {
	close(r.stopChan)
}

// GetCertificateFunc returns the function to be used in tls.Config.GetCertificate
func (r *Reloader) GetCertificateFunc() func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
		return r.cert.Load(), nil
	}
}
