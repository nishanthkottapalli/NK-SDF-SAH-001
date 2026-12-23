# Cumulative release lines
- v0.1.0: hosting foundation (Go, Podman, Quadlets, OpenResty, PostgreSQL)
- v0.2.0: isolation, accounts, credential management, policy, quotas
- v0.3.0: gVisor execution, durable jobs and resource enforcement
- v0.4.0: encrypted backups and tested replacement-host recovery
- v0.5.0: observability, audit and management
- v0.6.0: signed releases, SSCM, upgrade and rollback
- v0.7.0: bare metal, VM, VPS portability
- v0.8.0: production qualification

Use release gates, risk log, issue records, test evidence and explicit acceptance.
Never claim a skipped test as passed. No production data or secrets in repository.
