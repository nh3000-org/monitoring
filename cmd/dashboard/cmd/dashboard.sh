#!/bin/bash
go build dashboard.go
sudo cp ./dashboard /usr/local/bin/dashboard
./dashboard 
ls