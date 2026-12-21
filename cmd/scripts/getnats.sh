#!/bin/bash
echo "*****************************"
echo "Linux amd64 script"
echo "*****************************"
mkdir -p /opt/monitoring/nats
cd /opt/monitoring/nats
rm -fr /opt/monitoring/nats/*
mkdir -p /opt/monitoring/nats/cli
cd /opt/monitoring/nats/cli
clear
echo "Downloading NATS CLI..."
curl -L -o /opt/monitoring/nats/cli/nats-cli.tar.gz https://github.com/nats-io/natscli/releases/download/v0.5.2/nats-0.5.2-linux-amd64.zip
unzip nats-cli.tar.gz
rm nats-cli.tar.gz
cd na*
echo "NATS CLI downloaded and extracted successfully."
sudo cp nats /usr/local/bin/nats
echo "Downloading NATS Server..."
mkdir -p /opt/monitoring/nats/server
cd /opt/monitoring/nats/server
curl -L -o /opt/monitoring/nats/server/nats-server.tar.gz https://github.com/nats-io/nats-server/releases/download/v2.15.4/nats-server-v2.15.4-linux-386.tar.gz
tar -xzf nats-server.tar.gz
rm nats-server.tar.gz
cd na*
echo "NATS Server downloaded and extracted successfully."
echo "Create nats system"
mkdir -p /opt/monitoring/nats/jetstream
sudo cp nats-server /usr/local/bin/nats-server
sudo nats-server -js --sd /opt/monitoring/nats/jetstream  
nats stream add "LEAFSTREAM" --subjects "LEAF.>" --storage file 
nats stream add "MASTERSTREAM" --subjects "MASTER.>" --storage file  
nats stream list
