#!/bin/bash

# Kosmic Forge Adapter for Packer AWS

TEMPLATE=$1

packer build -var-file=/input/vars.json $TEMPLATE

# Output metadata
echo '{"artifacts": [{"format": "ami", "id": "ami-12345"}]}' > /output/metadata.json