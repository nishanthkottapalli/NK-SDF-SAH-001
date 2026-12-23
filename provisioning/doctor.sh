#!/bin/sh
# Read-only prerequisite probe. Does not establish runtime compatibility.
set -eu
failed=0
check() {
 if "$@" >/dev/null 2>&1; then printf 'PASS %s\n' "$*"; else printf 'FAIL %s\n' "$*" >&2; failed=1; fi
}
if [ "$(id -u)" -eq 0 ]; then echo "FAIL run under the intended project account" >&2; exit 1; fi
for cmd in podman crun systemctl newuidmap newgidmap; do check command -v "$cmd"; done
check test "$(stat -fc %T /sys/fs/cgroup)" = cgroup2fs
check grep -q "^$(id -un):" /etc/subuid
check grep -q "^$(id -un):" /etc/subgid
check systemctl --user show-environment
check test "$(podman info --format '{{.Host.Security.Rootless}}')" = true
check test "$(podman info --format '{{.Host.CgroupsVersion}}')" = v2
for tool in openresty certbot runsc age restic cosign trivy; do
 if command -v "$tool" >/dev/null 2>&1; then printf 'FOUND %s\n' "$tool"; else printf 'NOT FOUND %s (feature unavailable or host-managed)\n' "$tool"; fi
done
echo "Presence checks are not proof of isolation, sandbox compatibility or TLS."
exit "$failed"
