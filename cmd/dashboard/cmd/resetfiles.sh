#!/bin/bash
rm /opt/monitoring/preferences.json
go build dashboard.go
sudo cp ./dashboard /usr/local/bin/dashboard
./dashboard 
ls
