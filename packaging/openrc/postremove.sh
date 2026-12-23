#!/bin/sh
set -e

if command -v rc-service >/dev/null 2>&1 && [ -d /run/openrc ]; then
    rc-service compocd stop >/dev/null 2>&1 || true
fi

if command -v rc-update >/dev/null 2>&1; then
    rc-update del compocd default >/dev/null 2>&1 || true
fi
