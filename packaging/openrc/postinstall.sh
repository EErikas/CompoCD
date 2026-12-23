#!/bin/sh
set -e

# Add to default runlevel if OpenRC is present
if command -v rc-update >/dev/null 2>&1 && [ -d /run/openrc ]; then
    rc-update add compocd default >/dev/null 2>&1 || true
fi
