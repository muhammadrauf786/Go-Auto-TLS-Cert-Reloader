# Changelog

## [0.1.0] - 2026-12-27

Initial public release, published 2026-12-27.

Repository created: 2026-08-02. First commit committer date: 2026-07-10, which predates repository creation and is labelled here for honesty, not as the release date.

### Added

- TLS certificate reloader with atomic pointer swap and GetCertificate callback
- Background ModTime polling with fallback to the previous valid certificate on failure
- Self signed certificate reload test and professional README and community files
