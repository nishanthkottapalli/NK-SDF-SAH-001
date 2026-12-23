#!/bin/sh
# Install built binaries and the private project daemon; no privileged actions.
# Refuses overwriting a different version. Run from the checkout.
set -eu
umask 077
if [ "$(id -u)" -eq 0 ]; then echo 'Run as dedicated non-root project account' >&2; exit 1; fi
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
sh provisioning/doctor.sh
make verify
mkdir -p "$HOME/.local/bin" "$HOME/.config/systemd/user"
for name in sah sah-policy sah-backup sah-metrics sah-verify; do
 dest="$HOME/.local/bin/$name"
 if [ -e "$dest" ] || [ -L "$dest" ]; then
  if [ -L "$dest" ] || ! cmp -s "bin/$name" "$dest"; then echo "Refusing overwrite: $dest" >&2; exit 1; fi
 fi
done
unit="$HOME/.config/systemd/user/sah.service"
if [ -e "$unit" ] || [ -L "$unit" ]; then
 if [ -L "$unit" ] || ! cmp -s templates/systemd/sah.service "$unit"; then echo "Refusing overwrite: $unit" >&2; exit 1; fi
fi
for name in sah sah-policy sah-backup sah-metrics sah-verify; do
 dest="$HOME/.local/bin/$name"
 if [ ! -e "$dest" ]; then install -m 0755 "bin/$name" "$dest"; fi
done
if [ ! -e "$unit" ]; then install -m 0600 templates/systemd/sah.service "$unit"; fi
systemctl --user daemon-reload
systemctl --user enable --now sah.service
"$HOME/.local/bin/sah" status
