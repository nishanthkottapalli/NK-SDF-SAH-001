# Logical PostgreSQL backup

Install restic and build sah-backup. Configure a separately controlled encrypted
repository. Initialise it using restic, keep the recovery password independently,
and use a protected environment file that references RESTIC_PASSWORD_FILE.
Do not commit credentials. Use an encrypted host filesystem for temporary dumps.

Copy the backup service/timer to the project user systemd directory, then enable
sah-backup@APP.timer. Run the service manually before relying on the schedule.
Confirm repository snapshots and run restic check. Retrieve a specific snapshot
with sah-backup restore-files SNAPSHOT_ID /absolute/new/directory. The command
refuses existing destinations. Restore the SQL/roles only on a separate trusted
PostgreSQL host after inspecting the contents. Role SQL contains sensitive data.

The backup is logical, not PITR. No application-consistent file snapshot,
retention, remote deletion protection, SQLite/secret recovery or automated
database restoration is implemented. RPO/RTO have not been measured.
