# Operations

Inspect deployment records using sah status. Inspect actual unit state and logs
using systemctl --user status and journalctl --user -u sah-APP-app.service.
Use the project account, never expose the management socket publicly.

sah-metrics prints Prometheus text exposition on stdout; a collector can invoke
it under the project account and publish the resulting .prom file by atomic
rename in an appropriately permissioned node-exporter textfile directory.
Handle collector failures and stale files explicitly. No HTTP listener is
introduced. The example alert rule requires a configured Prometheus collector.

Registry "started" means a successful systemd start request, not app readiness.
The current operation journal is not a tamper-resistant security audit log.
Grafana, authenticated dashboard, metrics transport, actual health probes,
alert delivery, backup/expiry metrics and audit retention are pending.
