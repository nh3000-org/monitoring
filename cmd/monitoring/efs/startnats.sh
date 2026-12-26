#!/bin/sh
rm /opt/monitoring/nats.log
nats-server --trace -c /opt/monitoring/nats.conf 2>/opt/monitoring/nats.log