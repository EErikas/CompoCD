#!/bin/sh
set -e

if [ -d /run/systemd/system ]; then
    systemctl daemon-reload >/dev/null 2>&1 || true
    # Restart only if the service is already active (i.e., during an upgrade)
    if systemctl is-active --quiet compocd.service; then
        systemctl restart compocd.service >/dev/null 2>&1 || true
    fi
fi
