# NK-SDF-SAH-001 — Secure Application Host

Development branch v0.1.0. Linux-native infrastructure platform with
OpenResty instead of Caddy. NOT production qualified.

## Build and plan

Requires Go 1.23+ on Linux. Run `make verify` (downloads pinned direct
dependencies; go.sum and transitive lock review remain pending).
`bin/sah plan examples/application.json` prints Quadlets, required secrets,
service name and OpenResty configuration. Initial format is strict JSON.

## Deploy on a disposable Debian 13 host

Install Podman 5.x, crun, uidmap, passt, systemd user session support and
OpenResty. Create a dedicated non-root application account with disjoint
subuid/subgid allocations; enable linger as administrator. Log into that
account and verify rootless and cgroup v2 via `podman info`. Install the
binary under `~/.local/bin/sah` and copy templates/systemd/sah.service to
`~/.config/systemd/user/sah.service`. Run:
```sh
systemctl --user daemon-reload
systemctl --user enable --now sah.service
```
The gRPC socket is private to the account (0600). The per-account SQLite WAL
registry records deployment intents and results. A successful apply records
"started", not externally verified readiness. No global account registry yet.

Build or pull a compatible non-root app image in that account; change the
example image, domain and unused host port. The app must listen on 8080,
use /data if needed and read DATABASE_PASSWORD_FILE if postgres is enabled.
```sh
openssl rand -hex 32 | podman secret create sah-koop-db-admin -
openssl rand -hex 32 | podman secret create sah-koop-db-app -
bin/sah apply examples/application.json
bin/sah status
systemctl --user status sah-koop-app.service
curl http://127.0.0.1:18001/
```
Database initialisation creates a non-superuser application role.
Credential changes do not rotate an already-initialised database.
Preserve persistent volumes. Changed manifests are rejected.

See [OpenResty ingress](docs/ingress.md) for operator-assisted TLS.
Do not deploy sensitive workloads yet. Missing host manager, automatic ACME,
cross-account isolation, health validation, transactional updates and live
acceptance tests are release blockers. No Caddy dependencies.

## Branch policy
Each version is cumulative. main stays unchanged until explicitly approved.
A version branch is a development line, not proof of production readiness.
See project-management/acceptance/v0.1.0.md.
