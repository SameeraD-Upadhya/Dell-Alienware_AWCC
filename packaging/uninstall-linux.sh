#!/usr/bin/env sh
set -eu

if [ "$(id -u)" -ne 0 ]; then
  echo "error: run uninstall-linux.sh as root (sudo ./uninstall-linux.sh [--purge])" >&2
  exit 1
fi

PURGE=0
if [ "${1:-}" = "--purge" ]; then
  PURGE=1
fi

systemctl disable --now g15ctrl.service 2>/dev/null || true
if [ -x /usr/local/bin/g15ctrl ]; then
  /usr/local/bin/g15ctrl reset 2>/dev/null || true
fi

rm -f /etc/systemd/system/g15ctrl.service
rm -f /usr/lib/systemd/system-sleep/g15ctrl
rm -f /usr/local/bin/g15ctrl
rm -rf /run/g15ctrl

if [ "$PURGE" -eq 1 ]; then
  rm -rf /etc/g15ctrl
fi

systemctl daemon-reload
echo "G15Ctrl uninstalled."
