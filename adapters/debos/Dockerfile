# Debos Adapter

FROM debian:bookworm-slim

# Install debos and dependencies
RUN apt-get update && apt-get install -y \
    debos \
    qemu-user-static \
    binfmt-support \
    dosfstools \
    e2fsprogs \
    parted \
    systemd-container \
    debootstrap \
    python3 \
    python3-pip \
    jq \
    curl \
    && rm -rf /var/lib/apt/lists/*

# Copy adapter script
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
COPY recipes/ /recipes/

RUN chmod +x /usr/local/bin/entrypoint.sh

WORKDIR /workspace

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]