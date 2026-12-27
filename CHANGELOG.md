# Changelog

This file lists the changes of each version of Calyx. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the versions follow
[Semantic Versioning](https://semver.org/). Before version 1.0, a minor version can change the
API.

## [Unreleased]

### Changed

- The TypeScript client SDK has a new name, `@calyx-api/client-sdk`, and it is on npm. Change the
  imports from `@calyx/client-sdk` to `@calyx-api/client-sdk`.
- The Python client SDKs, `calyx-client-sdk` and `calyx-client-sdk-core`, are on PyPI.
- The Go client SDK is on pkg.go.dev, and its scripts no longer need `GOPRIVATE`. The VB6 client
  SDK is a zip on each GitHub release.

## [0.2.0] - 2026-12-27

### Added

- The core sends a new pairing code when the phone asks for one during a pairing, with no
  notification on the phone. When WhatsApp wants the person to ask for the code, the pairing ends
  with `DEADLINE_EXCEEDED`.

### Changed

- The dependencies are at their latest versions: gRPC 1.86, pgx 5.14, `golang.org/x/crypto`
  0.62, go-sqlite3 1.14.55, and the packages of the panel and of the TypeScript client SDK
  (Vite 8.4, Playwright 1.66, ts-proto 2.25 and others).
- whatsmeow is at the commit of 2026-12-22.
- The panel uses Scalar 0.9.107 for the API docs, and version 6 of its fonts. The limit of the
  JavaScript of `/docs` is now 1,520,000 bytes (gzip).
- TypeScript 7 checks and builds the panel and the TypeScript client SDK.
- The TypeScript client SDK has new generated code from ts-proto 2.25. A `Duration` in JSON now
  has the protobuf format, for example `"1.5s"`.

### Documentation

- The README has a section on the API docs at `/docs`, with a screenshot.
- The README has a section with frequently asked questions.
- The README says that the support of the Meta Cloud API is not finished.

## [0.1.0] - 2026-11-26

The first public version.

### Added

- The core (Go): instances through WhatsApp Web (whatsmeow) or the Meta Cloud API, pairing with
  a QR code or a pairing code, sends with pacing, bulk jobs, signed webhooks and a gRPC API.
  An optional Redis queue for the webhooks.
- The backend (Go, PostgreSQL): the public HTTP API, users, organizations and clients with
  isolation between tenants, API keys, quotas, mail alerts when an instance disconnects, and an
  MCP server at `/mcp`.
- The panel (React): instances, pairing, clients, webhooks, API keys, bulk jobs, and the API
  reference at `/docs`.
- The client SDKs: TypeScript and Go (backend and core), PHP and Python (backend and core), and
  VB6 (backend).
- Docker Compose files for four installations, from the core alone to everything with HTTPS.

[Unreleased]: https://github.com/CSMarckitus/calyx/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/CSMarckitus/calyx/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/CSMarckitus/calyx/releases/tag/v0.1.0
