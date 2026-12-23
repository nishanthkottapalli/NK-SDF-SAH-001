# NK-SDF-SAH-001 — Secure Application Host

Development branch v0.1.0. Linux-native infrastructure platform; OpenResty
instead of Caddy. This first increment is a working configuration compiler
and initial rootless installation path, NOT production qualified.

## Build and plan

Requires Go 1.23+ on Linux. Run `make verify`.
`bin/sah plan examples/application.json` prints generated Quadlets, required
secrets, service name and proposed OpenResty configuration. JSON is a strict
initial manifest format (also a YAML 1.2 subset).

## Deploy on a disposable Debian 13 host

Install Podman 5.x, crun, uidmap, passt, systemd user session support and
OpenResty. Create a dedicated non-root application account with disjoint
subuid/subgid allocations; enable linger as administrator. Log into that
account, check `podman info` reports rootless and cgroup v2. Build or pull a
compatible non-root app image in that account; change the example image,
domain and unused host port. The app must listen on 8080, use /data if needed
and read DATABASE_PASSWORD_FILE if postgres is enabled.

For the example, create two independent passwords (never commit them):
```sh
openssl rand -hex 32 | podman secret create sah-koop-db-admin -
openssl rand -hex 32 | podman secret create sah-koop-db-app -
bin/sah apply examples/application.json
systemctl --user status sah-koop-app.service
curl http://127.0.0.1:18001/
```
Database initialisation creates a separate non-superuser role. Secret changes
do not rotate an already-initialised database. Preserve persistent volumes.

See [OpenResty ingress](docs/ingress.md) for operator-assisted TLS. Do not
deploy sensitive workloads yet. The initial apply refuses changed files
rather than attempting destructive updates. It is not a transaction and
does not provide a deployment registry, authenticated gRPC, SQLite state,
global port allocation or automatic ACME. Host tests are pending.
See [release gates](project-management/acceptance/v0.1.0.md).

## Branch policy
Each version is cumulative. main remains unchanged until explicit approval.
A version branch is a development line, not proof of production readiness.
