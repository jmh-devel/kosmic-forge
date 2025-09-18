#!/bin/bash

# Kosmic Forge Adapter for bootc

CONTAINER=$1

podman build -t $CONTAINER .

# Output metadata
echo '{"artifacts": [{"format": "oci", "ref": "'$CONTAINER'"}]}' > /output/metadata.json