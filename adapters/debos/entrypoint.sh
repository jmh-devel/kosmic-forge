#!/bin/bash
set -euo pipefail

# Debos Adapter Entrypoint
echo "Starting Debos adapter..."

# Parse input JSON from stdin
INPUT_JSON=$(cat)

# Extract configuration
RECIPE=$(echo "$INPUT_JSON" | jq -r '.recipe // "debian-minimal.yaml"')
SUITE=$(echo "$INPUT_JSON" | jq -r '.suite // "bookworm"')
ARCH=$(echo "$INPUT_JSON" | jq -r '.arch // "amd64"')
MIRROR=$(echo "$INPUT_JSON" | jq -r '.mirror // "http://deb.debian.org/debian"')

echo "Building with Debos:"
echo "  Recipe: $RECIPE"
echo "  Suite: $SUITE"
echo "  Architecture: $ARCH"
echo "  Mirror: $MIRROR"

# Create build directories
BUILD_DIR="/workspace/build"
OUTPUT_DIR="/workspace/outputs"
mkdir -p "$BUILD_DIR" "$OUTPUT_DIR"

# Copy recipe
if [[ -f "/workspace/recipes/$RECIPE" ]]; then
    cp "/workspace/recipes/$RECIPE" "$BUILD_DIR/recipe.yaml"
elif [[ -f "/recipes/$RECIPE" ]]; then
    cp "/recipes/$RECIPE" "$BUILD_DIR/recipe.yaml"
else
    echo "Recipe not found: $RECIPE"
    exit 1
fi

# Set environment variables for debos
export DEBIAN_SUITE="$SUITE"
export DEBIAN_ARCH="$ARCH"
export DEBIAN_MIRROR="$MIRROR"

# Run debos
echo "Running debos build..."
cd "$BUILD_DIR"

debos \
    --cpus=2 \
    --memory=2048MB \
    --artifactdir="$OUTPUT_DIR" \
    recipe.yaml || {
    echo "Debos build failed"
    exit 1
}

# Find built artifacts
ARTIFACTS=()
for artifact in "$OUTPUT_DIR"/*.img "$OUTPUT_DIR"/*.qcow2 "$OUTPUT_DIR"/*.tar.gz; do
    if [[ -f "$artifact" ]]; then
        ARTIFACTS+=("$artifact")
    fi
done

if [[ ${#ARTIFACTS[@]} -eq 0 ]]; then
    echo "No artifacts found after build"
    exit 1
fi

# Generate metadata for each artifact
ARTIFACT_JSON="["
for i, artifact in "${!ARTIFACTS[@]}"; do
    BASENAME=$(basename "$artifact")
    SIZE=$(stat -c%s "$artifact")
    CHECKSUM=$(sha256sum "$artifact" | cut -d' ' -f1)
    
    # Determine artifact type from extension
    case "$BASENAME" in
        *.img) TYPE="raw" ;;
        *.qcow2) TYPE="qcow2" ;;
        *.tar.gz) TYPE="rootfs" ;;
        *) TYPE="unknown" ;;
    esac
    
    if [[ $i -gt 0 ]]; then
        ARTIFACT_JSON+=","
    fi
    
    ARTIFACT_JSON+="{
        \"type\": \"$TYPE\",
        \"path\": \"$BASENAME\",
        \"size\": $SIZE,
        \"checksum\": {
            \"algorithm\": \"sha256\",
            \"value\": \"$CHECKSUM\"
        },
        \"metadata\": {
            \"suite\": \"$SUITE\",
            \"arch\": \"$ARCH\",
            \"recipe\": \"$RECIPE\"
        }
    }"
done
ARTIFACT_JSON+="]"

# Generate final metadata
cat > "$OUTPUT_DIR/metadata.json" << EOF
{
    "artifacts": $ARTIFACT_JSON,
    "success": true,
    "logs": []
}
EOF

echo "Debos adapter completed successfully"
echo "Generated $(echo "$ARTIFACT_JSON" | jq length) artifacts"