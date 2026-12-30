#!/bin/bash
mkdir -p /opt/monitoring/certs
cd /opt/monitoring/certs
rm ca*
rm srv*
openssl genpkey -algorithm ML-DSA-65 -out ca.key
openssl req -x509 -new -key ca.key -days 3650 \
  -subj "/CN=PQ Root CA" \
  -addext "basicConstraints=critical,CA:true" \
  -addext "keyUsage=critical,keyCertSign,cRLSign" \
  -out ca.pem
  openssl genpkey -algorithm ML-DSA-65 -out srv.key
openssl req -new -key srv.key -subj "/CN=pq.example.com" -out srv.csr
echo "subjectAltName=DNS:pq.example.com" > srv.ext
openssl x509 -req -in srv.csr -CA ca.pem -CAkey ca.key \
  -days 365 -extfile srv.ext -out srv.pem