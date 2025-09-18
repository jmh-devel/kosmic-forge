# OSBuild Adapter

FROM registry.fedoraproject.org/fedora:39

# Install osbuild and dependencies
RUN dnf install -y \
    osbuild \
    osbuild-composer \
    python3 \
    python3-pip \
    && dnf clean all

# Copy adapter script
COPY adapter.py /usr/local/bin/adapter.py
COPY entrypoint.sh /usr/local/bin/entrypoint.sh

RUN chmod +x /usr/local/bin/entrypoint.sh

WORKDIR /workspace

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]