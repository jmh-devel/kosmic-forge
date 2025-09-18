#!/bin/bash

# Kosmic Forge Adapter for virt-customize

INPUT_IMAGE=$1
OUTPUT_IMAGE=$2

# Run virt-customize
virt-customize -a $INPUT_IMAGE -o $OUTPUT_IMAGE --run-command 'echo "Customized"'

# Output metadata
echo '{"artifacts": [{"format": "qcow2", "path": "'$OUTPUT_IMAGE'"}]}' > /output/metadata.json