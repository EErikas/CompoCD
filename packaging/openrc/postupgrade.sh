#!/bin/sh
set -e

# Restart only if the service is currently running
if command -v rc-service >/dev/null 2>&1 && [ -d /run/openrc ]; then
    if rc-service compocd status >/dev/null 2>&1; then
        rc-service compocd restart >/dev/null 2>&1 || true
    fi
fi
