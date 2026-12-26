#!/bin/bash
echo "*****************************"
echo "Linux script"
echo "*****************************"
nats stream add "MONITORING" --subjects "MONITORING.>" --storage file 
#nats stream add "MASTERSTREAM" --subjects "MASTER.>" --storage file  
nats stream list