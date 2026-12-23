# Host profiles

Reference platform: Debian 13 on bare metal, KVM/QEMU or full Linux VPS.
These are target profiles, not verified support claims.

For each profile provision a disposable host, current security updates, a
dedicated non-root account with nonoverlapping subordinate UID/GID mappings,
cgroups v2, user systemd and lingering. Install Podman, crun, uidmap, passt,
Go, make and required tools from trusted package repositories. Use a separate
operator-controlled OpenResty service. Enable only intended public ports
using reviewed host firewall rules. Do not enable untrusted code execution.

Log into the project account and run:

    sh provisioning/doctor.sh
    sh provisioning/install-user.sh

The installer builds and tests first, then installs user binaries and the
private daemon without sudo. It refuses replacement of existing different
binaries; controlled upgrades remain pending. TLS is operator-assisted.

Bare metal: check physical disk health, quotas and independent backups.
VM: check guest kernel features and snapshot/restore consistency.
VPS: check provider firewall, rootless user namespace policy and quotas.
For every profile run all mandatory acceptance tests; no automatic host
provisioning, offline package, Terraform or Ansible is delivered yet.
