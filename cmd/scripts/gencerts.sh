#!/bin/bash
mkdir -p /opt/monitoring/certs
cd /opt/monitoring/certs
rm mld*
echo "Generating Post Quantum Certificates..."
echo "Generating mldsa private key..."
openssl genpkey -algorithm mldsa65  -provparam ml-dsa.output_formats=seed-only -out mldsa65-seed.pem
echo "MLDSA-65 seedkey generated successfully."
echo "Extracting the public key..."
openssl pkey -in mldsa65-seed.pem -pubout -out mldsa65-pub.pem
echo "MLDSA-65 public key generated successfully."      
openssl req -new -x509 -days 11499 -key mldsa65-seed.pem -out mldsa65-cert.crt -subj "/CN=127.0.0.1" -addext "subjectAltName=DNS:nats-server,IP:127.0.0.1" -addext "keyUsage=critical,digitalSignature" -addext "extendedKeyUsage=serverAuth" -batch
echo "Self-signed certificate generated successfully."
echo "All certificates generated successfully." 
