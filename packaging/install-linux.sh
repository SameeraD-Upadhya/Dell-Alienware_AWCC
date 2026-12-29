#!/usr/bin/env sh
set -eu

if [ "$(id -u)" -ne 0 ]; then
  echo "error: run install-linux.sh as root (sudo ./install-linux.sh)" >&2
  exit 1
fi

DIR="$(cd "$(dirname "$0")" && pwd)"

install -m 0755 "$DIR/g15ctrl" /usr/local/bin/g15ctrl
install -m 0644 "$DIR/g15ctrl.service" /etc/systemd/system/g15ctrl.service
install -m 0755 "$DIR/g15ctrl-sleep.sh" /usr/lib/systemd/system-sleep/g15ctrl
mkdir -p /etc/g15ctrl
chmod 0750 /etc/g15ctrl

systemctl daemon-reload
systemctl enable --now g15ctrl.service
echo "G15Ctrl installed and started."
