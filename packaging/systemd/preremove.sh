#!/bin/sh
set -e

# $1 = "remove" (deb) or "0" (rpm) indicates full uninstall (not an upgrade)
if [ "$1" = "remove" ] || [ "$1" = "0" ]; then
    if [ -d /run/systemd/system ]; then
        systemctl stop compocd.service >/dev/null 2>&1 || true
        systemctl disable compocd.service >/dev/null 2>&1 || true
    fi
fi
