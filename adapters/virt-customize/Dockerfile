FROM fedora:latest

RUN dnf install -y libguestfs-tools && dnf clean all

COPY adapter.sh /usr/local/bin/adapter.sh
RUN chmod +x /usr/local/bin/adapter.sh

ENTRYPOINT ["/usr/local/bin/adapter.sh"]