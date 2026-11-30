#!/bin/bash
# ENROLL TLS ADMIN
echo '######################### Enrolling the TLS admin ################################'
./fabric-ca-client enroll -d -u https://admin:<PASSWORD>@hlf-premise-tls-ca:30000 --id.type admin --csr.cn admin --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/admin
# ENROLL CA ADMIN
echo '######################### Enrolling the CA admin ################################'
./fabric-ca-client enroll -d -u https://admin:<PASSWORD>@hlf-premise-ca:30001 --csr.cn admin --csr.names "C=PT,ST=Test,L=Local,O=Test" --id.type admin --tls.certfiles  $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/admin

# REGISTER orgx 
echo '######################### Register orgx ################################'
./fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgx --id.secret <PASSWORD> --csr.cn orgx --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/admin
# ENROLL orgx
echo '######################### Enroll orgx ################################'
./fabric-ca-client enroll -d -u https://orgx:<PASSWORD>@hlf-premise-ca:30001 --csr.cn orgx --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/orgx

# REGISTER orgx-peer1 TLS
echo '######################### Register orgx-peer1 TLS ################################'
./fabric-ca-client register -d -u https://hlf-premise-tls-ca:30000 --id.type peer --id.name orgx-peer1 --id.secret <PASSWORD> --csr.cn orgx-peer1 --csr.hosts "orgx-peer1,hlf-network" --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles  $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/admin
# ENROLL orgx-peer1 TLS
echo '######################### Enroll orgx-peer1 TLS ################################'
./fabric-ca-client enroll -d -u https://orgx-peer1:<PASSWORD>@hlf-premise-tls-ca:30000 --id.type peer --csr.cn orgx-peer1 --csr.hosts "orgx-peer1,hlf-network" --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles  $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/orgx-peer1
# REGISTER orgx-peer1
echo '######################### Register orgx-peer1 ################################'
./fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgx-peer1 --id.secret <PASSWORD> --csr.cn orgx-peer1 --csr.names "C=PT,ST=Test,L=Local,O=Test" --csr.hosts "orgx-peer1,hlf-network" --id.type peer --tls.certfiles  $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/admin
# ENROLL orgx-peer1
echo '######################### Enroll orgx-peer1 ################################'
./fabric-ca-client enroll -d -u https://orgx-peer1:<PASSWORD>@hlf-premise-ca:30001 --csr.cn orgx-peer1 --csr.names "C=PT,ST=Test,L=Local,O=Test"  --csr.hosts "orgx-peer1,hlf-network" --id.type peer --tls.certfiles  $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/orgx-peer1

# REGISTER orgx-orderer TLS
echo '######################### Register orgx-orderer TLS ################################'
./fabric-ca-client register -d -u https://hlf-premise-tls-ca:30000 --id.name orgx-orderer --id.secret <PASSWORD> --csr.cn orgx-orderer --csr.hosts "orgx-orderer" --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/admin
# ENROLL orgx-orderer TLS
echo '######################### Enroll orgx-orderer TLS ################################'
./fabric-ca-client enroll -d -u https://orgx-orderer:<PASSWORD>@hlf-premise-tls-ca:30000 --csr.cn orgx-orderer --csr.hosts "orgx-orderer" --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/orgx-orderer
# REGISTER orgx-orderer
echo '######################### Register orgx-orderer ################################'
./fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgx-orderer --id.secret <PASSWORD> --id.type orderer --csr.hosts "orgx-orderer" --csr.cn orgx-orderer --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/admin
# ENROLL orgx-orderer
echo '######################### Enroll orgx-orderer ################################'
./fabric-ca-client enroll -d -u https://orgx-orderer:<PASSWORD>@hlf-premise-ca:30001  --id.type orderer --csr.hosts "orgx-orderer" --csr.cn orgx-orderer --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/orgx-orderer


# REGISTER orgy
echo '######################### Register orgy ################################'
./fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgy --id.secret <PASSWORD> --csr.cn orgy --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/admin
# ENROLL orgy
echo '######################### Enroll orgy ################################'
./fabric-ca-client enroll -d -u https://orgx:<PASSWORD>@hlf-premise-ca:30001 --csr.cn orgy --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/orgy

# REGISTER orgy-peer1 TLS
echo '######################### Register orgy-peer1 ################################'
./fabric-ca-client register -d -u https://hlf-premise-tls-ca:30000 --id.type peer --id.name orgy-peer1 --id.secret <PASSWORD> --csr.cn orgy-peer1 --csr.hosts "orgy-peer1,hlf-network" --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles  $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/admin
# ENROLL orgy-peer1 TLS
echo '######################### Enroll orgy-peer1 ################################'
./fabric-ca-client enroll -d -u https://orgy-peer1:<PASSWORD>@hlf-premise-tls-ca:30000 --id.type peer --csr.cn orgy-peer1 --csr.hosts "orgy-peer1,hlf-network" --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles  $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/orgy-peer1
# REGISTER orgy-peer1
echo '######################### Register orgy-peer1 ################################'
./fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgy-peer1 --id.secret <PASSWORD> --csr.cn orgy-peer1 --csr.names "C=PT,ST=Test,L=Local,O=Test"  --csr.hosts "orgy-peer1,hlf-network" --id.type peer --tls.certfiles  $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/admin
# ENROLL orgy-peer1
echo '######################### Enroll orgy-peer1 ################################'
./fabric-ca-client enroll -d -u https://orgy-peer1:<PASSWORD>@hlf-premise-ca:30001 --csr.cn orgy-peer1 --csr.names "C=PT,ST=Test,L=Local,O=Test"  --csr.hosts "orgy-peer1,hlf-network" --id.type peer --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/orgy-peer1

# REGISTER orgy-orderer TLS
echo '######################### Register orgy-orderer ################################'
./fabric-ca-client register -d -u https://hlf-premise-tls-ca:30000 --id.name orgy-orderer --id.secret <PASSWORD> --csr.cn orgy-orderer --csr.hosts "orgy-orderer" --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/admin
# ENROLL orgy-orderer TLS
echo '######################### Enroll orgy-orderer ################################'
./fabric-ca-client enroll -d -u https://orgy-orderer:<PASSWORD>@hlf-premise-tls-ca:30000 --csr.cn orgy-orderer --csr.hosts "orgy-orderer" --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/orgy-orderer
# REGISTER orgy-orderer
echo '######################### Register orgy-orderer ################################'
./fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgy-orderer --id.secret <PASSWORD> --id.type orderer --csr.hosts "orgy-orderer" --csr.cn orgy-orderer --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/admin
# ENROLL orgy-orderer
echo '######################### Enroll orgy-orderer ################################'
./fabric-ca-client enroll -d -u https://orgy-orderer:<PASSWORD>@hlf-premise-ca:30001  --id.type orderer --csr.hosts "orgy-orderer" --csr.cn orgy-orderer --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/orgy-orderer

# REGISTER orgz
echo '######################### Register orgz ################################'
./fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgz --id.secret <PASSWORD> --csr.cn orgz --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/admin
# ENROLL orgz
echo '######################### Enroll orgz ################################'
./fabric-ca-client enroll -d -u https://orgz:<PASSWORD>@hlf-premise-ca:30001 --csr.cn orgz --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/orgz

# REGISTER orgz-orderer TLS
echo '######################### Register orgz-orderer TLS ################################'
./fabric-ca-client register -d -u https://hlf-premise-tls-ca:30000 --id.name orgz-orderer --id.secret <PASSWORD> --csr.cn orgz-orderer --csr.hosts "orgz-orderer" --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/admin
# ENROLL orgz-orderer TLS
echo '######################### Enroll orgz-orderer TLS ################################'
./fabric-ca-client enroll -d -u https://orgz-orderer:<PASSWORD>@hlf-premise-tls-ca:30000 --csr.cn orgz-orderer --csr.hosts "orgz-orderer" --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/orgz-orderer
# REGISTER orgz-orderer
echo '######################### Register orgz-orderer################################'
./fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgz-orderer --id.secret <PASSWORD> --id.type orderer --csr.hosts "orgz-orderer" --csr.cn orgz-orderer --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/admin
# ENROLL orgz-orderer
echo '######################### Enroll orgz-orderer ################################'
./fabric-ca-client enroll -d -u https://orgz-orderer:<PASSWORD>@hlf-premise-ca:30001  --id.type orderer --csr.hosts "orgz-orderer" --csr.cn orgz-orderer --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/orgz-orderer

# REGISTER client TLS
echo '######################### Register client TLS ################################'
./fabric-ca-client register -d -u https://hlf-premise-tls-ca:30000 --id.name client --id.secret <PASSWORD> --csr.cn client --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/admin
# ENROLL client TLS
echo '######################### Enroll client TLS ################################'
./fabric-ca-client enroll -d -u https://client:<PASSWORD>@hlf-premise-tls-ca:30000 --csr.cn client --csr.hosts "client" --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles $PWD/root-certificates/tls-root-cert.pem --mspdir $PWD/materials/tls-cert/client
# REGISTER orgz-orderer
echo '######################### Register client ################################'
./fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name client --id.secret <PASSWORD>  --csr.hosts "client" --csr.cn client --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/admin
# ENROLL orgz-orderer
echo '######################### Enroll client ################################'
./fabric-ca-client enroll -d -u https://client:<PASSWORD>@hlf-premise-ca:30001  --csr.hosts "client" --csr.cn client --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles $PWD/root-certificates/ca-root-cert.pem --mspdir $PWD/materials/cert/client