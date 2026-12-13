# monitoring

A project to monitor a network and report using a ssh terminal dashboard and NATS to move results out of the network for public comsumption.  It is proposed to use a single binary for SNMP and Dashboard functions.

The system uses most archetetures to collect in-network statistics.  It scans its network daily for new devices using ping and SNMP walk to identify devices.  The local NATS server is updated with the devices and status.  Errors are propagated to a MASTER NATS Server for remidation.

# Scheduling

Scheduled tasks are implemented using GO's threads. One thread per device monitored.  Traps and queries SNMP and  sends ping's then waits for reply.  Supports PDU configurations to remotely cycle power to a device as a first line of recovery.

# Encryption

Post Quantum Encryption is used to inhibit AI from Breaking security.  Perform key generation on a developers machine, the esp32 is too slow for this process.  The same key is used everywhere, keep it protected.

## Generate ML-DSA-65 private key
openssl genpkey -algorithm mldsa65 -out mldsa-privatekey.pem

# Extract public key
openssl pkey -in mldsa-privatekey.pem -pubout -out mldsa-publickey.pem

## Create self-signed certificate
openssl req -new -x509 -key mldsa-privatekey.pem -out mldsa65.crt -days 365 \
  -subj "/CN=pq-test.example.com"   

# Uses The Following:

Bubble Tea Terminal Utility - https://github.com/charmbracelet/bubbletea/tree/main

SNMP SERVER - https://github.com/nh300-org/snmp GoSNMPServer privatized to snmp

- Provides smtp services for all devices that support MIBS.  Can be used for control in the TUI if supported, ex:  PDU for power control

NATS - https://github.com/nats-io/nats-server

All messages are in JSON format with individual commands embedded

- For messaging, local nodes on the SNMP SERVER that can connect to a master server for outside distribution
- Queues
  - NODES - Process commands in network
  - SERVER - Pass errors and status to server by node id

- Nodes Commands
  - ADD - To add A device to monitoring
  - REMOVE - To remove a device from monitoring
  - SNMP - To process SNMP commands to a device
  - SCAN - To scan a network

- Proposed Communications
  - Local Agents collect data and update local NATS
  - Local NATS updates SERVER NATS
  - Local NATS scans SERVER NATS for new COMMANDS
  - Local NATS stores SERVER and LOCAL commands and executes

# Nodes And Server Storage

- NATS
  - JSON files for configuration

  - DEVICES Stored in local NATS Node and SERVER Nats by UUID for each node
