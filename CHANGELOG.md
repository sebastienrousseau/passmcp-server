<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com> -->
<!-- SPDX-License-Identifier: GPL-3.0-only -->

# Changelog

All notable changes to passmcp-server are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions are
[Semantic Versioning](https://semver.org/) shaped.

**This repository carries passmcp's version.** It is in lockstep with
[passmcp](https://github.com/sebastienrousseau/passmcp): it wraps passmcp's
release — the container image is built on passmcp's image for the same
version — so its version is passmcp's latest release, exactly, and a release
here with nothing in it is the version rule working.

## [Unreleased]

## [0.0.11] — 2026-12-05

### Added

- **ClusterFuzzLite fuzzes every pull request.** `FuzzServe` and
  `FuzzAllowlist`, whose seeds `go test` only replayed, are built with
  libFuzzer and AddressSanitizer (`.clusterfuzzlite/`) and fuzzed for
  five minutes per pull request (`cflite_pr.yml`). The actions and the
  OSS-Fuzz builder image are pinned, and `DEVELOPMENT.md` records them.

### Changed

- **In lockstep with passmcp 0.0.11.** The image builds on `ghcr.io/sebastienrousseau/passmcp@sha256:b1cf3f4b22d2d684dab84168d3d59bfea1c8a208f895c1854770db5fe3b1dac9`, the multi-arch image passmcp's release published for 0.0.11, and every install line and the registry listing name the release. Written by the sync workflow for passmcp's release; passmcp's own changelog says what changed in the diagnostic.

### Fixed

- **A 2026-07-28 request without its `_meta` is refused.** A request
  whose `params._meta` lacks `io.modelcontextprotocol/protocolVersion` or
  `io.modelcontextprotocol/clientCapabilities` now gets JSON-RPC -32602
  instead of an answer that assumed capabilities the client never
  declared. A connection that opened with `initialize` is on a handshake
  revision and is unaffected.
- **Every 2026-07-28 result carries `resultType` and the server's
  identity.** Results to a 2026-07-28 request now include
  `"resultType": "complete"`, which the revision requires, and
  `io.modelcontextprotocol/serverInfo` in `_meta`, which it recommends.
  Results on a handshake revision are unchanged.
- **`tools/list` and `server/discover` carry caching hints.** Both
  results now state `ttlMs` (one hour) and `cacheScope: "public"`
  (SEP-2549): they are fixed for the life of the process and the same
  for every caller, so a client need not fetch them again each session.

### Security

- **Go 1.26.11 is the minimum toolchain**, from 1.26.9. The `go`
  directive moves so no build resolves a standard library affected by
  GO-2026-6809 (`crypto/x509`, fixed in 1.26.10) or GO-2026-6859
  (`net/http`, fixed in 1.26.11). govulncheck found neither reachable
  from this module under 1.26.9; the floor keeps every build off the
  affected standard library.

## [0.0.10] — 2026-11-13

### Changed

- **In lockstep with passmcp 0.0.10.** The image builds on `ghcr.io/sebastienrousseau/passmcp@sha256:161d1d5773ecb768db95e14f8e70cce4cf58a84b8a723db16da11d629cf15fe1`, the multi-arch image passmcp's release published for 0.0.10, and every install line and the registry listing name the release. Written by the sync workflow for passmcp's release; passmcp's own changelog says what changed in the diagnostic.
- **Attestations are verified by passmcp-reporting 0.0.10.** `go.mod`
  requires the family's 0.0.10 release. Its verifier packages are
  unchanged from 0.0.9, so `passmcp_verify_attestation` answers exactly
  as before.
- **Registry metadata in `glama.json` moves to 0.0.10**, matching
  `server.json` and the container image tag.
- **README family table lists all 15 lockstep repositories**, adding the
  six Apache-2.0 MCP language SDKs (`passmcp-sdk-go`,
  `passmcp-sdk-python`, `passmcp-sdk-java`, `passmcp-sdk-cpp`,
  `passmcp-sdk-typescript`, and `passmcp-sdk-rust`) alongside the
  existing nine family repositories.

## [0.0.9] — 2026-11-12

### Changed

- **In lockstep with passmcp 0.0.9.** The image builds on `ghcr.io/sebastienrousseau/passmcp@sha256:2f3be37521a05e7106ffa9568ebc9f8a9dd1103caa81d094d202d37dd294e2e2`, the multi-arch image passmcp's release published for 0.0.9, and every install line and the registry listing name the release. Written by the sync workflow for passmcp's release; passmcp's own changelog says what changed in the diagnostic.
- **Attestations are verified by passmcp-reporting 0.0.9.** `go.mod`
  requires the family's 0.0.9 release. Its verifier packages are
  unchanged from 0.0.8, so `passmcp_verify_attestation` answers exactly
  as before.
- **GitHub Actions updated**: `github/codeql-action` 4.39.3,
  `docker/login-action` 4.8.0, `sigstore/cosign-installer` 4.1.3,
  `goreleaser/goreleaser-action` 7.3.0, `DavidAnson/markdownlint-cli2-action`
  25.0.0, `actions/setup-python` 7.1.0, and `ossf/scorecard-action`
  2.5.0, pinned by digest.

### Fixed

- **`glama.json` version and REUSE annotation**: `glama.json` moves from
  `0.0.5` to `0.0.9` and is annotated in `REUSE.toml` so `reuse lint`
  covers every file in the tree.

### Security

- The manual's build tree (`docs/requirements.txt`) floors
  `certifi >= 2026.10.19` (PYSEC-2026-4320, GHSA-6q48-6c7w-9gw2; it pinned
  2026.7.22). Only certifi moves; the header records pip-tools 7's
  `--no-emit-index-url` spelling of the compile command.

## [0.0.8] — 2026-10-18

### Changed

- **In lockstep with passmcp 0.0.8.** The image builds on `ghcr.io/sebastienrousseau/passmcp@sha256:756eddf26e50db9a925052947778cbc6cb25b4151a5bc6f644af55c04a91ac95`, the multi-arch image passmcp's release published for 0.0.8, and every install line and the registry listing name the release. Written by the sync workflow for passmcp's release; passmcp's own changelog says what changed in the diagnostic.
- **Attestations are verified by passmcp-reporting 0.0.8.** `go.mod`
  requires the family's 0.0.8 release. Its verifier packages are
  unchanged from 0.0.7, so `passmcp_verify_attestation` answers exactly
  as before. Nothing else in the server changed: this release is the
  version rule working.

### Fixed

- **The manual's index lists every release page.** `docs/index.md`
  stopped at 0.0.4; it now lists 0.0.5 to 0.0.8, as the manual's
  Releases navigation does.

## [0.0.7] — 2026-10-17

### Changed

- **In lockstep with passmcp 0.0.7.** The image builds on `ghcr.io/sebastienrousseau/passmcp@sha256:ae285e9b8f55c560615b7afad94f37e3c43f9689128c0270fb3b3048be476065`, the multi-arch image passmcp's release published for 0.0.7, and every install line and the registry listing name the release. Written by the sync workflow for passmcp's release; passmcp's own changelog says what changed in the diagnostic.
- **Build with Go 1.26.9.** The `go` directive moves from 1.26.8, whose
  standard library carries thirteen advisories `govulncheck` reports
  against this module: twelve in `net/http`, its HTTP/2 server,
  `net/textproto`, `crypto/tls` and `html/template`, and one in `os` on
  Windows (GO-2026-6599 to GO-2026-6617). None is reachable from this
  server's code, but CI and the release workflow build with the `go.mod`
  toolchain, so release binaries carried that standard library. All are
  fixed in 1.26.9, as in passmcp.
- **GitHub Actions updated**: `actions/upload-artifact` 7.0.2 and
  `github/codeql-action` 4.38.3, pinned by digest
  ([#12](https://github.com/sebastienrousseau/passmcp-server/pull/12)).

### Fixed

- **The 0.0.5 release notes no longer claim a licence change.**
  `docs/releases/v0.0.5.md` said 0.0.5 moved to a dual Apache-2.0 and
  MIT licence; passmcp-server is, and was, GPL-3.0-only. The published
  release page never carried the claim.

## [0.0.6] — 2026-10-12

### Changed

- **In lockstep with passmcp 0.0.6.** The image builds on `ghcr.io/sebastienrousseau/passmcp@sha256:b5cf306d1c8a4f33f9e59a027d01855188f6a178ec25559d057e21aec7672ca5`, the multi-arch image passmcp's release published for 0.0.6, and every install line and the registry listing name the release. Written by the sync workflow for passmcp's release; passmcp's own changelog says what changed in the diagnostic.

## [0.0.5] — 2026-10-01

### Changed

- **In lockstep with passmcp 0.0.5.** The image builds on `ghcr.io/sebastienrousseau/passmcp@sha256:3ace41f48c51cd688d39734c4183328f12d8e7ec867fcb8d47f451d27798fe7d`, the multi-arch image passmcp's release published for 0.0.5, and every install line and the registry listing name the release. Written by the sync workflow for passmcp's release; passmcp's own changelog says what changed in the diagnostic.

## [0.0.4] — 2026-09-30

### Added

- **A README demo**, rendered from `.github/demo.tape` by `make demo`: an
  agent's view of the server over stdio: its version tool, then a real
  passmcp check of an example MCP server through it.

### Changed

- **In lockstep with passmcp 0.0.4.** The image builds on `ghcr.io/sebastienrousseau/passmcp@sha256:a619e709cddc568394e7bf3b700f9ca44d925c658087c882d5a077ad65cdfdc7`, the multi-arch image passmcp's release published for 0.0.4, and every install line and the registry listing name the release. Written by the sync workflow for passmcp's release; passmcp's own changelog says what changed in the diagnostic.
- **Release pages are published in the family layout** by the release
  workflow itself (Highlights, What's Changed, Checksums, Full Changelog),
  so no page is rewritten by hand after a release.

## [0.0.3] — 2026-09-30

The family's third release. The three tools, their arguments and their
results are the 0.0.1 ones.

### Added

- **Fuzz targets for the stdio loop and the allowlist.** `FuzzServe`
  feeds arbitrary input to the server and checks that stdout carries
  only JSON-RPC responses and that passmcp is never pointed at an
  endpoint the default allowlist refuses; `FuzzAllowlist` checks that an
  accepted endpoint is always a credential-free http or https URL named
  by loopback or by an allowlist entry.

### Changed

- **In lockstep with passmcp 0.0.3.** The image builds on `ghcr.io/sebastienrousseau/passmcp@sha256:88668e403cb4fe2e63032e9d69550acb59a449701d1f2ab1b52d436e96806dad`, the multi-arch image passmcp's release published for 0.0.3, and every install line and the registry listing name the release. Written by the sync workflow for passmcp's release; passmcp's own changelog says what changed in the diagnostic.

### Fixed

- **The sync workflow keeps a release to one pull request.** On
  passmcp's release dispatch it opened its own pull request into `main`,
  beside the release branch's. When `feat/vX.Y.Z` exists it now commits
  the pins onto that branch instead, and opens a pull request only when
  there is no release branch.
- **The registry listing's publishing guide names the right login.**
  `com.sebastienrousseau/passmcp-server` is a domain namespace, which the
  registry grants on DNS proof for `sebastienrousseau.com`; the guide said
  GitHub login, which grants only `io.github.sebastienrousseau/*`.

## [0.0.2] — 2026-09-29

The family's second release. The three tools, their arguments and their
results are the 0.0.1 ones; what changed is how the repository is built,
checked and documented.

### Added

- **`make install` and `make uninstall`.** A `GNUmakefile` installs the
  binary and its bash, zsh and fish completions under `PREFIX` (default
  `/usr/local`), staged under `DESTDIR` for packagers. CI stages an
  install, runs the binary and checks that uninstall leaves nothing.
- **A coverage badge and an OpenSSF Scorecard.** The Manual workflow
  publishes `coverage.json`, measured from the commit it deploys, beside
  the manual on GitHub Pages; a Scorecard workflow publishes this
  repository's score.
- **Decision records** 0001 to 0004 for the decisions made with the first
  commit, and `docs/COMPARISON.md` and `docs/BENCHMARKS.md` with the
  evidence and method behind the README's tables.
- **A dev container** that boots to a working `make`.

### Changed

- **In lockstep with passmcp 0.0.2.** The image builds on `ghcr.io/sebastienrousseau/passmcp@sha256:fb15e3a3ff2bc2270ce308778ead54da3f10bd0f8160aaab4a06a60a2da6bbdb`, the multi-arch image passmcp's release published for 0.0.2, and every install line and the registry listing name the release. Written by the sync workflow's rewrite step on the release branch; passmcp's own changelog says what changed in the diagnostic.
- **passmcp-reporting at its 0.0.2 release.** `go.mod` required a
  pre-release pseudo-version; it now requires the tagged release, and
  `make versions` fails when the two disagree.
- **The README follows the family standard**: the seven-badge row, the
  family table linking all nine components, and a release for every
  capability rather than a vague status.
- **Complexity ceilings are a lint gate**: cyclomatic 10, cognitive 15 and
  60 lines per function. The five functions over them were split, with no
  change in behaviour, and so were the two in `scripts/spdx_sweep.go`,
  which the linter does not see because it builds only with `go run`.
- `ARCHITECTURE.md` moved to `docs/ARCHITECTURE.md`.

### Fixed

- **The install lines were never version-checked.**
  `scripts/verify-release-versions.sh` and the sync workflow looked for the
  module path the project had before its rename, so they matched nothing:
  a stale `go install` line passed the release check, and a sync would not
  have moved it. Both now match `satellion.com/...`, and the check fails
  if it finds no install line at all.
- **The sync workflow no longer stops on this file's shape.** It read the
  release's entries only from an `## [Unreleased]` section, which this
  file did not have, so passmcp's next release dispatch would have ended
  in an error. It now dates an undated `## [X.Y.Z]` section a release
  branch opened ahead of the release, or else moves the `## [Unreleased]`
  entries, and leaves an empty `## [Unreleased]` above either way.
- **`make family` accepts the family manifest's new status names.**
  Schema 2 of passmcp's `ecosystem.json` calls a released component
  `released` where schema 1 said `shipping`; the check accepts both, so it
  holds before and after passmcp's manifest moves.

## [0.0.1] — 2026-09-29

The first release.

### Added

- **passmcp as MCP tools.** An agent can evaluate an MCP server, or check an
  attestation about one, from inside the editor. The tools are read-only,
  the targets allowlisted, and no credential is ever sent.

[Unreleased]: https://github.com/sebastienrousseau/passmcp-server/compare/v0.0.11...HEAD
[0.0.11]: https://github.com/sebastienrousseau/passmcp-server/releases/tag/v0.0.11
[0.0.10]: https://github.com/sebastienrousseau/passmcp-server/releases/tag/v0.0.10
[0.0.9]: https://github.com/sebastienrousseau/passmcp-server/releases/tag/v0.0.9
[0.0.8]: https://github.com/sebastienrousseau/passmcp-server/releases/tag/v0.0.8
[0.0.7]: https://github.com/sebastienrousseau/passmcp-server/releases/tag/v0.0.7
[0.0.6]: https://github.com/sebastienrousseau/passmcp-server/releases/tag/v0.0.6
[0.0.5]: https://github.com/sebastienrousseau/passmcp-server/releases/tag/v0.0.5
[0.0.4]: https://github.com/sebastienrousseau/passmcp-server/releases/tag/v0.0.4
[0.0.3]: https://github.com/sebastienrousseau/passmcp-server/releases/tag/v0.0.3
[0.0.2]: https://github.com/sebastienrousseau/passmcp-server/releases/tag/v0.0.2
[0.0.1]: https://github.com/sebastienrousseau/passmcp-server/releases/tag/v0.0.1
