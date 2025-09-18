FROM debian:latest

# Install debos
RUN apt-get update && apt-get install -y debos && rm -rf /var/lib/apt/lists/*

COPY adapter.sh /usr/local/bin/adapter.sh
RUN chmod +x /usr/local/bin/adapter.sh

ENTRYPOINT ["/usr/local/bin/adapter.sh"]