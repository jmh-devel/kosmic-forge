#!/bin/bash

# Kosmic Forge Adapter for osbuild-composer

# Read spec from stdin or file
SPEC_FILE=${1:-/dev/stdin}
SPEC=$(cat $SPEC_FILE)

# Parse blueprint
BLUEPRINT=$(echo $SPEC | jq -r '.with.blueprint // "minimal.toml"')

# Run osbuild
osbuild --store /tmp/osbuild-store --output /output /blueprints/$BLUEPRINT

# Output metadata
echo '{"artifacts": [{"format": "qcow2", "path": "/output/disk.qcow2"}]}' > /output/metadata.json