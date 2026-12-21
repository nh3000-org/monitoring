#!/bin/bash
mkdir -p /opt/monitoring/nats
cd /opt/monitoring/nats
rm -fr /opt/monitoring/nats/*

echo "Downloading NATS Server..."
curl -L -o /opt/monitoring/nats/nats-server.tar.gz https://github.com/nats-io/nats-server/releases/download/v2.15.4/nats-server-v2.15.4-linux-386.tar.gz
tar -xzf nats-server.tar.gz
rm nats-server.tar.gz
cd na* 
echo "NATS Server downloaded and extracted successfully."
sudo cp nats-server /usr/local/bin/nats-server
