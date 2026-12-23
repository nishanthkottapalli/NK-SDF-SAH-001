# NK-SDF-SAH-001 — Secure Application Host

v0.8.0 development snapshot. **Not production ready.**
This is cumulative work across eight separate development branches.
OpenResty is the sole ingress target; no Caddy dependency.

## Build and inspect
Requires Linux, Go 1.23+, make and network access to Go modules.
```sh
make verify
bin/sah validate examples/application.json
bin/sah plan examples/application.json
```
The first GitHub Actions checkout failed before tests; a successful build
and live installation have not been confirmed. Dependency checksums must
be generated and reviewed before release.

## Deploy only on disposable infrastructure
Read docs/deployment.md and docs/ingress.md.
Use a dedicated non-root account, prepare trusted tools, run the host doctor
and installer. Prepare application image, DNS, credentials and free host port.
Use an app that reads DATABASE_PASSWORD_FILE and listens on the manifest port.
For the example:
```sh
openssl rand -hex 32 | podman secret create sah-koop-db-admin -
openssl rand -hex 32 | podman secret create sah-koop-db-app -
bin/sah apply examples/application.json
bin/sah status
```
The registry records "started", not readiness. Changed manifests are refused.
Operator-assisted OpenResty TLS is described in the ingress guide.
Keep the original application data and do not test with confidential files.

## Other cumulative tooling
- sah-policy: offline resource budget check (not enforced in apply)
- sandbox: policy/lease logic only; execution disabled
- sah-backup: logical PostgreSQL capture to restic and isolated retrieval
- sah-metrics: private RPC-backed registry metrics
- sah-verify: explicit Cosign/Trivy preflight (not mandatory admission)
- provisioning/: non-root host probe and installation
- tests/acceptance/smoke.sh: limited existing-deployment checks

Read project-management/status.md, risks.md and acceptance/v0.*.0.md.
Do not use this branch as evidence of production qualification.
