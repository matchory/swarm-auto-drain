# Changelog

All notable changes to swarm-auto-drain are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and
the project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Stability guarantees for the HTTP contract, env var names, and on-disk paths are
spelled out under the [Compatibility](#compatibility) section below.

## [Unreleased]

### Changed

- **Docker SDK.** The coordinator talks to dockerd through
  `github.com/moby/moby/client` instead of the frozen
  `github.com/docker/docker` module, where Docker fixes no longer land. The
  daemon must speak Docker API 1.40 or later (Docker 19.03+). Behaviour is
  unchanged.

## [2.1.0] — 2026-12-07

### Added

- **Debian packages.** Each release also carries
  `swarm-auto-drain_<version>_amd64.deb` and `_arm64.deb`, holding the release
  binary as `/usr/bin/swarm-auto-drain` and nothing else, and publishes them to
  the apt repository at deb.matchory.net.

## [2.0.1] — 2026-10-22

### Fixed

- **`/acquire` waits for the containers to stop.** The drain poll counted tasks
  with desired state `running`, which swarm flips to `shutdown` the moment a
  node drains, so `/acquire` returned at once while the node's containers were
  still running. It now counts tasks by their actual state.
- **A node an operator drained stays drained.** `/acquire` from a node that
  is `drain` or `pause` without holding a slot now answers 423 and changes
  nothing. Before, it took a slot, and the `/release` after its reboot set the
  node active.

## [2.0.0] — 2026-10-22

The coordinator becomes a host service on the managers. Contract:
`docs/specs/2026-10-22-v2-host-coordinator-design.md`.

### Changed

- **Runs under systemd on every manager**, outside the swarm, listening on the
  manager's tailnet address (`LISTEN_ADDR`, required, one address). v1's
  global service drained its own replica along with the node, so nothing could
  reactivate the node after the reboot.
- **Identity from the tailnet:** tailscaled's WhoIs names the peer; it must
  carry one of `ALLOWED_TAGS` and be a node of the swarm.
- **Reboot slots replace the lock:** `WORKER_SLOTS` worker slots and one
  manager slot, as Docker Configs `<SLOT_PREFIX>-N` / `-manager`. Slots never
  expire.
- **API:** `POST /acquire` (slot + drain), `POST /release` (active + free),
  `GET /status`, `GET /healthz`.
- **Metrics:** `swarm_auto_drain.slots.{acquire,release,hold}` replace the
  lock instruments; identity resolutions are counted by outcome only.
- Releases publish static linux/amd64 and linux/arm64 binaries with
  `SHA256SUMS`, an SPDX SBOM, and build-provenance and SBOM attestations
  (`gh attestation verify <file> --owner matchory`). No container image or
  `install.sh` is published any more; v2 runs the coordinator as a host
  service on the managers.

### Removed

- The global-service mode, worker → manager forwarding, the overlay
  encryption check, the role detector, the Unix socket and SO_PEERCRED trust.
- The TTL lock and stale steal, `/lock`, `/drain`, `/active`, `/role`,
  `/managers/health`.
- The `trigger`, `resume`, `install`, `uninstall` and `stack` subcommands and
  the daemon-side policy (windows, blackout file, kill switch): the caller
  owns its host scripts.
- `NODE_HOSTNAME`, `LOCK_TTL_SECONDS`, `LOCK_CONFIG_NAME`,
  `ROLE_RECHECK_SECONDS`, `FORWARD_TIMEOUT_SECONDS`,
  `MANAGER_DISCOVERY_TTL_SECONDS`, `UNIX_SOCKET_*`, `ALLOW_UNENCRYPTED_OVERLAY`.

## [1.0.0] — 2026-05-28

First stable release. The HTTP contract, env var names, install layout, and the
`stack` / `install` / `trigger` subcommands are now covered by semver.

### Added

- **Cluster coordinator.** Single Go binary deployed as a Swarm global service.
  One replica per node; the same image runs on managers and workers and decides
  per-request which mode to operate in, so `docker node promote` / `demote`
  takes effect without restarting the service.
- **Cluster reboot mutex** backed by a Docker Config (`swarm-auto-drain-lock`).
  `docker config create` is atomic on the name and acts as the CAS primitive.
  Stale holders are reclaimed by peers after `LOCK_TTL_SECONDS`, with the
  steal+recreate race shrunk by re-inspecting the document before deletion and
  verifying ownership after the recreate.
- **Quorum-aware drain.** A manager refuses to drain unless
  `floor(N/2) + 1` *other* managers remain reachable. Drain polls until task
  count hits zero or `DRAIN_TIMEOUT_SECONDS` elapses; SIGTERM grace is sized
  to let an in-flight drain run to completion.
- **Worker → manager forwarding** over the encrypted Swarm overlay. Hop-by-hop
  headers are stripped, the manager cache is invalidated on every failed
  attempt, and retries cover the propagation window when a peer task has just
  joined and isn't yet in the manager's task list.
- **IP-derived identity.** Caller hostname is resolved server-side from the
  TCP source IP via the swarm task list; the `X-Origin-Node` header is
  advisory only and a mismatch fails the request. Loopback callers use the
  replica's own `NODE_HOSTNAME`.
- **Host-side surface.** `swarm-auto-drain install` provisions the
  `swarm-coord` group, the Unix socket directory, `/etc/default/swarm-auto-drain`,
  and the three systemd units (`trigger.timer`, `trigger.service`,
  `resume.service`). `swarm-auto-drain trigger` is the timer's entrypoint and
  speaks to the local replica over the Unix socket.
- **Stack rendering.** `swarm-auto-drain stack` prints a deploy-ready Compose
  file pinned to the binary's own version, with the Unix-socket bind, the
  encrypted overlay, and the `{{.Node.Hostname}}` template injection wired up.
- **OpenTelemetry metrics**, opt-in. Either Prometheus pull
  (`METRICS_LISTEN_ADDR`) or OTLP push (`OTEL_EXPORTER_OTLP_ENDPOINT`). Covers
  lock acquire/release/steal/hold, drain duration and `tasks_remaining`, role
  refreshes and transitions, forwarder attempts and cache invalidations,
  identity resolution outcomes, and HTTP route latency on a bounded allowlist.
- **Fail-closed startup.** The replica refuses to start if any attached
  overlay isn't encrypted, or if swarm service-name self-discovery returns
  empty. `ALLOW_UNENCRYPTED_OVERLAY=true` is the documented dev/test escape
  hatch and emits a loud warning.
- **Curl-bashable install script** with checksum verification against the
  release's `.sha256` companion file.

### Documentation

- HTTP contract spec at `docs/specs/2026-05-25-coordinator-design.md` (status
  codes, JSON shapes, identity rules — asserted by the handlers test suite).
- Metrics catalogue at `docs/specs/2026-05-27-metrics-design.md`.
- Host-side policy reference at `docs/specs/2026-05-26-daemon-side-policy.md`.
- Operator install guide at `docs/guide.md`.
- Architecture notes for contributors at `CLAUDE.md`.

## Compatibility

Starting with v1.0.0, the following surfaces follow semver:

- **HTTP contract** — paths, methods, status codes, and JSON shapes documented
  in the current spec (`docs/specs/2026-10-22-v2-host-coordinator-design.md`
  from v2). Breaking changes bump the major version.
- **Env var names and semantics** documented in the README's Configuration
  table. New vars may be added in minor releases with safe defaults; removals
  or semantic changes bump the major version.
- **Subcommand surface** (`run`, `version` from v2) and their flags.
- **Slot Config names and data** (from v2), since operators read and remove
  them by hand.

Not covered by semver: internal Go package layout under `internal/`, log
message wording, metric attribute values that aren't part of the metric's
documented identity, and the contents of `docs/plans/` (historical artifacts).

[Unreleased]: https://github.com/matchory/swarm-auto-drain/compare/v2.1.0...HEAD
[2.1.0]: https://github.com/matchory/swarm-auto-drain/compare/v2.0.1...v2.1.0
[2.0.1]: https://github.com/matchory/swarm-auto-drain/compare/v2.0.0...v2.0.1
[2.0.0]: https://github.com/matchory/swarm-auto-drain/compare/v1.0.0...v2.0.0
[1.0.0]: https://github.com/matchory/swarm-auto-drain/releases/tag/v1.0.0
