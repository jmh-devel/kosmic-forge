FROM registry.fedoraproject.org/fedora:latest

# Install osbuild and composer
RUN dnf install -y osbuild osbuild-composer composer-cli && dnf clean all

# Copy adapter script
COPY adapter.sh /usr/local/bin/adapter.sh
RUN chmod +x /usr/local/bin/adapter.sh

ENTRYPOINT ["/usr/local/bin/adapter.sh"]