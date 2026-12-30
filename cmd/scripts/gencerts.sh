#!/bin/bash

echo "*****************************"
echo "Linux amd64 script"
echo "*****************************"
mkdir -p /opt/monitoring/cfssl
cd /opt/monitoring/cfssl
clear
echo "Downloading Cloudflare SSL..."
curl -L -o /opt/monitoring/cfssl/cfssl https://github.com/cloudflare/cfssl/releases/download/v1.7.2/cfssl_1.7.2_linux_amd64
chmod +x /opt/monitoring/cfssl/cfssl
sudo cp cfssl /usr/local/bin/cfssl
echo "Downloading Cloudflare SSL JSON..."
curl -L -o /opt/monitoring/cfssl/cfssljson https://github.com/cloudflare/cfssl/releases/download/v1.7.2/cfssljson_1.7.2_linux_amd64
chmod +x /opt/monitoring/cfssl/cfssljson
echo "Cloudflare SSL downloaded and extracted successfully."
sudo cp cfssljson /usr/local/bin/cfssljson
cd /opt/monitoring
 echo "root "
 cfssl  genkey -initca ca-root-csr.json | cfssljson -bare ca-root
 echo "intermediate gen"
cfssl gencert -initca intermediate-ca.json | cfssljson -bare intermediate-ca
 echo "intermediate sign"
 cfssl sign -ca ca-root.pem -ca-key ca-root-key.pem -config ca-config.json -profile intermediate-ca intermediate-ca.csr | cfssljson -bare intermediate-ca
 echo "generate server"
cfssl gencert -ca ca-root.pem -ca-key ca-root-key.pem -config=ca-config.json -profile=server server-csr.json | cfssljson -bare server
echo "generate client"
cfssl gencert -ca ca-root.pem -ca-key ca-root-key.pem -config=ca-config.json -profile=client client-csr.json | cfssljson -bare client
echo "sign server"
#/opt/nats/ssl/cfssl sign -ca ca-root.pem -ca-key ca-root-key.pem -config ca-config.json -profile intermediate_ca intermediate_ca.csr | /opt/nats/ssl/cfssljson -bare intermediate_ca
cfssl sign -ca ca-root.pem -ca-key ca-root-key.pem -config ca-config.json -profile server server.csr | cfssljson -bare server
echo "sign client"
cfssl sign -ca ca-root.pem -ca-key ca-root-key.pem -config ca-config.json -profile client client.csr | cfssljson -bare client
echo "caroot "
#openssl x509 -noout -text -in ca-root.pem
echo "intermediate "
#openssl x509 -noout -text -in intermediate_ca.pem
echo "server "
#openssl x509 -noout -text -in server.pem
echo "client "
#openssl x509 -noout -text -in client.pem
