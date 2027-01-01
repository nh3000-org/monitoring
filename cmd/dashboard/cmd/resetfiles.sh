#!/bin/bash
sudo systemctl stop nats
rm -fR /opt/monitoring/jetstream
rm /opt/monitoring/nats.conf
rm /opt/monitoring/preferences.json

go build dashboard.go
sudo cp ./dashboard /usr/local/bin/dashboard
./dashboard 
ls
