#!/bin/bash
set -euo pipefail

# OSBuild Adapter Entrypoint
echo "Starting OSBuild adapter..."

# Parse input JSON from stdin
INPUT_JSON=$(cat)

# Extract configuration from JSON
BLUEPRINT=$(echo "$INPUT_JSON" | jq -r '.blueprint // "minimal.toml"')
DISTRO=$(echo "$INPUT_JSON" | jq -r '.distro // "fedora-39"')
ARCH=$(echo "$INPUT_JSON" | jq -r '.arch // "x86_64"')
OUTPUT_FORMAT=$(echo "$INPUT_JSON" | jq -r '.format // "qcow2"')

echo "Building with OSBuild:"
echo "  Blueprint: $BLUEPRINT"
echo "  Distro: $DISTRO"
echo "  Architecture: $ARCH"
echo "  Format: $OUTPUT_FORMAT"

# Create build directory
BUILD_DIR="/workspace/build"
mkdir -p "$BUILD_DIR"

# Copy blueprint if provided
if [[ "$BLUEPRINT" != "null" ]]; then
    if [[ -f "/workspace/blueprints/$BLUEPRINT" ]]; then
        cp "/workspace/blueprints/$BLUEPRINT" "$BUILD_DIR/blueprint.toml"
    else
        echo "Blueprint file not found: $BLUEPRINT"
        exit 1
    fi
fi

# Run osbuild-composer
echo "Starting osbuild-composer..."
composer-cli blueprints push "$BUILD_DIR/blueprint.toml" || {
    echo "Failed to push blueprint"
    exit 1
}

# Extract blueprint name from file
BLUEPRINT_NAME=$(grep '^name =' "$BUILD_DIR/blueprint.toml" | cut -d'"' -f2)

# Start compose
COMPOSE_UUID=$(composer-cli compose start "$BLUEPRINT_NAME" "$OUTPUT_FORMAT" | grep -oE '[0-9a-f-]{36}')
echo "Started compose with UUID: $COMPOSE_UUID"

# Wait for completion
echo "Waiting for compose to complete..."
while true; do
    STATUS=$(composer-cli compose status | grep "$COMPOSE_UUID" | awk '{print $2}')
    echo "Compose status: $STATUS"
    
    case "$STATUS" in
        "FINISHED")
            echo "Compose completed successfully"
            break
            ;;
        "FAILED")
            echo "Compose failed"
            composer-cli compose log "$COMPOSE_UUID"
            exit 1
            ;;
        *)
            sleep 30
            ;;
    esac
done

# Download the image
echo "Downloading composed image..."
composer-cli compose image "$COMPOSE_UUID"

# Find the downloaded image
IMAGE_FILE=$(find . -name "${COMPOSE_UUID}-*.${OUTPUT_FORMAT}" -type f | head -1)
if [[ -z "$IMAGE_FILE" ]]; then
    echo "Failed to find composed image"
    exit 1
fi

# Move to output directory
OUTPUT_DIR="/workspace/outputs"
mkdir -p "$OUTPUT_DIR"
mv "$IMAGE_FILE" "$OUTPUT_DIR/"

# Get final image path
FINAL_IMAGE="$OUTPUT_DIR/$(basename "$IMAGE_FILE")"

# Calculate checksum
CHECKSUM=$(sha256sum "$FINAL_IMAGE" | cut -d' ' -f1)
SIZE=$(stat -c%s "$FINAL_IMAGE")

# Generate metadata
cat > "$OUTPUT_DIR/metadata.json" << EOF
{
    "artifacts": [
        {
            "type": "$OUTPUT_FORMAT",
            "path": "$(basename "$FINAL_IMAGE")",
            "size": $SIZE,
            "checksum": {
                "algorithm": "sha256",
                "value": "$CHECKSUM"
            },
            "metadata": {
                "distro": "$DISTRO",
                "arch": "$ARCH",
                "blueprint": "$BLUEPRINT_NAME",
                "compose_uuid": "$COMPOSE_UUID"
            }
        }
    ],
    "success": true,
    "logs": []
}
EOF

echo "OSBuild adapter completed successfully"
echo "Output: $FINAL_IMAGE"
echo "Checksum: $CHECKSUM"