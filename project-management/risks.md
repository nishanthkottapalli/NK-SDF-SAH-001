# Release-blocking risks

| ID | Risk | Mitigation |
|---|---|---|
| R01 | CI cannot fetch commit reference | Resolve checkout; capture exact test output |
| R02 | Rootless gVisor incompatibility | Keep execution disabled until real tests |
| R03 | Local upstream bypass across accounts | Restrict or authenticate upstream; negative tests |
| R04 | Failed deployment leaves partial files | Durable transactional reconciliation |
| R05 | Secrets in default Podman file storage | Implement encrypted store and key recovery |
| R06 | Unverified backups | Independent restore and integrity checks |
| R07 | Unenforced image/admission policy | Bind to deployment path and deny on failure |
| R08 | No global port/account allocation | Implement restricted host manager |
| R09 | Mutable tags and incomplete dependency lock | Pin image digests and commit reviewed go.sum |
| R10 | PostgreSQL/Quadlet integration untested | Run on reference Debian host before data use |
