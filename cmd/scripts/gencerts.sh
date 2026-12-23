#!/bin/bash
mkdir -p /opt/monitoring/certs
cd /opt/monitoring/certs
echo "Generating Post Quantum Certificates..."
echo "Generating mldsa private key..."
openssl genpkey -algorithm mldsa65 -out mldsa-privatekey.pem
echo "Private key generated successfully."
echo "Generating mldsa public key..."
openssl pkey -in mldsa-privatekey.pem -pubout -out mldsa-publickey.pem
echo "Public key generated successfully."  
echo "Generating mldsa self-signed certificate..."
openssl req -new -x509 -days 11499 -key mldsa-privatekey.pem -out mldsa-certificate.pem -subj "/C=US/ST=Florida/L=Crestview/O=NewHorizons3000/OU=Security/CN=nh3000.org"
echo "Self-signed certificate generated successfully."
echo "All certificates generated successfully." 
