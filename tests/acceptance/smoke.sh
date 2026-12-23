#!/bin/sh
# Non-destructive smoke checks against an already deployed reference app.
# A successful smoke test is NOT production qualification.
set -eu
if [ "$#" -ne 2 ]; then echo 'usage: smoke.sh APP EXPECTED_HTTPS_URL' >&2; exit 2; fi
app=$1
url=$2
case "$app" in ''|*[!a-z0-9-]*|-*|*-) echo 'invalid application name' >&2; exit 2;; esac
case "$url" in https://*) ;; *) echo 'require HTTPS URL' >&2; exit 2;; esac
if [ "$(id -u)" -eq 0 ]; then echo 'run as project user' >&2; exit 2; fi
test "$(podman info --format '{{.Host.Security.Rootless}}')" = true
test "$(podman info --format '{{.Host.CgroupsVersion}}')" = v2
systemctl --user is-active --quiet sah.service
systemctl --user is-active --quiet "sah-$app-app.service"
podman network inspect "systemd-sah-$app-backend" --format '{{.Internal}}' | grep -qx true
# No -k; validates the certificate using the configured CA trust.
curl --fail --silent --show-error --max-time 15 --proto '=https' -- "$url" >/dev/null
echo 'PASS: rootless prerequisite, active service, internal network and HTTPS smoke checks'
echo 'Remaining live negative, readiness, resource, backup and failure tests are mandatory.'
