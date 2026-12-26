#!/bin/bash
rm /opt/monitoring/preferences.json
go build dashboard.go
./dashboard -resetprefs
ls
