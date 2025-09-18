#!/bin/bash

# Kosmic Forge Adapter for Debos

SPEC_FILE=${1:-/dev/stdin}
SPEC=$(cat $SPEC_FILE)

# Parse recipe
RECIPE=$(echo $SPEC | jq -r '.with.recipe // "recipe.yaml"')

# Run debos
debos --artifactdir /output $RECIPE

# Output metadata
echo '{"artifacts": [{"format": "qcow2", "path": "/output/disk.qcow2"}]}' > /output/metadata.json