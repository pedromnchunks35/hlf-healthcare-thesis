# Info
- We intend to create a very basic network for testing purposes of what could be a hlf network in this cluster styled architecture
# Prerequisites
- We need 3 orderers and we need 1 peer of each org
![hlf premise network](../../../assets/hlf-kuber-premise-network.png)
# Procedure
## 1. TLS CA
- After running the configs in the tls-ca with "kubectl apply -f .", we should have the content of the fabric-ca generated in the tls-ca config directory
- We taked the ca-cert.pem and inserted it inside of crypto-materials/root-certificates and named him tls-root-cert.pem
- We need the fabric-ca-client binaries installed and also a FABRIC_CA_CLIENT_HOME variable that equals the current directory we are in "export FABRIC_CA_CLIENT_HOME=$PWD"
  - Note that we have this config inside of our $HOME/.bashrc
  - In order to update it we need to use "source $HOME/.bashrc"
  - In our case we will establish the client home inside of crypto-materials
- We will enroll the certificate for the admin
  - In order to achieve that we need to understand that in the yaml config of the service.. when we want to establish a nodeport with a fixed port (30000), we also need to remove the "targetPort", otherwise inside the container the port will be other
  - Also we need to add "hlf-premise-tls-ca" mapped to the cluster ip address 192.168.1.86 in the /etc/hosts of the machine we are trying to establish the connection to enroll the certificate of the admin (this is because the fabric-ca config says that the host allowed to use the certificate are "hlf-premise-tls-ca")
  - With this beeing said, we can sucessfully enroll the certificate with the following command:
    ```
        fabric-ca-client enroll -d -u https://admin:<PASSWORD>@hlf-premise-tls-ca:30000 --id.type admin --csr.cn admin --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles ./root-certificates/tls-root-cert.pem  --mspdir ./materials/tls-cert/admin
    ```
## 2. CA
- After sucessfully creating the tls-ca, we need to dive in and create the ca
- To achieve that we need to configure the manifests almost the same way we did with the tls-ca
- Firstly lets register the CA for tls purposes
  ```
    fabric-ca-client register -d -u https://hlf-premise-tls-ca:30000 --id.name hlf-premise-ca --id.secret <PASSWORD> --csr.cn hlf-premise-ca --csr.hosts "hlf-premise-ca" --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles ./root-certificates/tls-root-cert.pem --mspdir ./materials/tls-cert/admin
  ```
- Enroll the CA tls certificate
  ```
    fabric-ca-client enroll -d -u https://hlf-premise-ca:<PASSWORD>@hlf-premise-tls-ca:30000 --csr.cn hlf-premise-ca --csr.hosts "hlf-premise-ca" --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles ./root-certificates/tls-root-cert.pem --mspdir ./materials/tls-cert/hlf-premise-ca/
  ```
- Also map the "hlf-premise-ca" to "192.168.1.86" like we did before
- Copy the private key (with a convencional name like key.pem) and the cert created for the tls profile of the CA that we are creating for the directory where it contains the ca configs (in my case im also creating a directory called tls-msp and putting the key.pem and cert.pem inside of it)
  - Remember to go to the fabric-ca-server-config.yaml and point those in the tls section
- Enroll the admin of the CA
  - We need to copy the cert.pem that we before inserted inside of the tls-msp for the CA and paste it in the root-certificates with the name "ca-root-cert.pem"
  - After we can enroll the admin like this:
  ```
    fabric-ca-client enroll -d -u https://admin:<PASSWORD>@hlf-premise-ca:30001 --csr.cn admin --csr.names "C=PT,ST=Test,L=Local,O=Test" --id.type admin --tls.certfiles  ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/admin
  ```
  - Note that this admin does not use a tls profile and it will be used for register certificates in the CA. This means that we can use a certificate with profile tls or not to register some entity. Because we need after both the tls certificate and cert normal for the admin and we have the sogregation between ca's we will apply the profile of tls in the tls-ca and non tls in the ca and this way they can be used together in the configs of the fabric but individually for usage of each CA
  - rename private key for key.pem
# 3. Creating orgx-peer1-couch
- Create the necessary components in the manifest
- Since this will be closed we need to enter the cmd of the pod and execute the following:
  ```
    curl -X PUT http://admin:<PASSWORD>@orgx-peer1-couch/_users
    curl -X PUT http://admin:<PASSWORD>@orgx-peer1-couch/_replicator
    curl -X PUT http://admin:<PASSWORD>@orgx-peer1-couch/_global_changes
  ```
# 4. Creating a peer
- Register the peer tls certificate
  ```
    fabric-ca-client register -d -u https://hlf-premise-tls-ca:30000 --id.type peer --id.name orgx-peer1 --id.secret <PASSWORD> --csr.cn orgx-peer1 --csr.hosts "orgx-peer1,hlf-network" --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles  root-certificates/tls-root-cert.pem --mspdir ./materials/tls-cert/admin
  ```
- Enroll the peer tls certificate
  ```
    fabric-ca-client enroll -d -u https://orgx-peer1:<PASSWORD>@hlf-premise-tls-ca:30000 --id.type peer --csr.cn orgx-peer1 --csr.hosts "orgx-peer1,hlf-network" --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles  root-certificates/tls-root-cert.pem --mspdir ./materials/tls-cert/orgx-peer1
  ```
- Rename private key to "key.pem"
- Register the peer1 in the CA because we already registered it in the tls-ca
  ```
    fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgx-peer1 --id.secret <PASSWORD> --csr.cn orgx-peer1 --csr.names "C=PT,ST=Test,L=Local,O=Test"  --csr.hosts "orgx-peer1,hlf-network" --id.type peer --tls.certfiles  ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/admin
  ```
- Enroll the peer1 certificate in the CA
  ```
    fabric-ca-client enroll -d -u https://orgx-peer1:<PASSWORD>@hlf-premise-ca:30001 --csr.cn orgx-peer1 --csr.names "C=PT,ST=Test,L=Local,O=Test"  --csr.hosts "orgx-peer1,hlf-network" --id.type peer --tls.certfiles  ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/orgx-peer1
  ```
- We will dispose the cryptographic materials as it is in the template
# Deploy orgx-orderer
- Register orgx in the normal ca
  ```
    fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgx --id.secret <PASSWORD> --csr.cn orgx --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/admin
  ```
- Enroll the orgx in the normal ca
  ```
    fabric-ca-client enroll -d -u https://orgx:<PASSWORD>@hlf-premise-ca:30001 --csr.cn orgx --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/orgx
  ```
  - Rename the private key to "key.pem"
- Register the orderer
  ```
    fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgx-orderer --id.secret <PASSWORD> --id.type orderer --csr.hosts "orgx-orderer" --csr.cn orgx-orderer --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles root-certificates/ca-root-cert.pem --mspdir ./materials/cert/admin
  ```
- Enroll the orderer
  ```
    fabric-ca-client enroll -d -u https://orgx-orderer:<PASSWORD>@hlf-premise-ca:30001  --id.type orderer --csr.hosts "orgx-orderer" --csr.cn orgx-orderer --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles root-certificates/ca-root-cert.pem --mspdir ./materials/cert/orgx-orderer
  ```
  - Rename the private key to "key.pem"
- Register the tls orderer
  ```
    fabric-ca-client register -d -u https://hlf-premise-tls-ca:30000 --id.name orgx-orderer --id.secret <PASSWORD> --csr.cn orgx-orderer --csr.hosts "orgx-orderer" --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles ./root-certificates/tls-root-cert.pem --mspdir ./materials/tls-cert/admin
  ```
- Enroll the tls orderer
  ```
    fabric-ca-client enroll -d -u https://orgx-orderer:<PASSWORD>@hlf-premise-tls-ca:30000 --csr.cn orgx-orderer --csr.hosts "orgx-orderer" --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles ./root-certificates/tls-root-cert.pem --mspdir ./materials/tls-cert/orgx-orderer
  ```
  - Rename the private key to "key.pem"
- We will dispose the cryptographic materials as it is in the template
- In order to make the creation easier we will register and enroll the orderers certificates of other orgs
- orgy-orderer
   - Register the orderer
      ```
      fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgy-orderer --id.secret <PASSWORD> --id.type orderer --csr.hosts "orgy-orderer" --csr.cn orgy-orderer --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles root-certificates/ca-root-cert.pem --mspdir ./materials/cert/admin
      ```
  - Enroll the orderer
    ```
      fabric-ca-client enroll -d -u https://orgy-orderer:<PASSWORD>@hlf-premise-ca:30001  --id.type orderer --csr.hosts "orgy-orderer" --csr.cn orgy-orderer --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles root-certificates/ca-root-cert.pem --mspdir ./materials/cert/orgy-orderer
    ```
    - Rename the private key to "key.pem"
  - Register the tls orderer
    ```
      fabric-ca-client register -d -u https://hlf-premise-tls-ca:30000 --id.name orgy-orderer --id.secret <PASSWORD> --csr.cn orgy-orderer --csr.hosts "orgy-orderer" --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles ./root-certificates/tls-root-cert.pem --mspdir ./materials/tls-cert/admin
    ```
  - Enroll the tls orderer
    ```
      fabric-ca-client enroll -d -u https://orgy-orderer:<PASSWORD>@hlf-premise-tls-ca:30000 --csr.cn orgy-orderer --csr.hosts "orgy-orderer" --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles ./root-certificates/tls-root-cert.pem --mspdir ./materials/tls-cert/orgy-orderer
    ```
- orgz-orderer
    - Register the orderer
      ```
      fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgz-orderer --id.secret <PASSWORD> --id.type orderer --csr.hosts "orgz-orderer" --csr.cn orgz-orderer --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles root-certificates/ca-root-cert.pem --mspdir ./materials/cert/admin
      ```
  - Enroll the orderer
    ```
      fabric-ca-client enroll -d -u https://orgz-orderer:<PASSWORD>@hlf-premise-ca:30001  --id.type orderer --csr.hosts "orgz-orderer" --csr.cn orgz-orderer --csr.names "C=PT,ST=Teste,L=Local,O=Teste" --tls.certfiles root-certificates/ca-root-cert.pem --mspdir ./materials/cert/orgz-orderer
    ```
    - Rename the private key to "key.pem"
  - Register the tls orderer
    ```
      fabric-ca-client register -d -u https://hlf-premise-tls-ca:30000 --id.name orgz-orderer --id.secret <PASSWORD> --csr.cn orgz-orderer --csr.hosts "orgz-orderer" --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles ./root-certificates/tls-root-cert.pem --mspdir ./materials/tls-cert/admin
    ```
  - Enroll the tls orderer
    ```
      fabric-ca-client enroll -d -u https://orgz-orderer:<PASSWORD>@hlf-premise-tls-ca:30000 --csr.cn orgz-orderer --csr.hosts "orgz-orderer" --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles ./root-certificates/tls-root-cert.pem --mspdir ./materials/tls-cert/orgz-orderer
    ```
    - rename the private key
- Now that we have the orgs material we will also dispose it in the orgx-orderer as in the template
# Deploy orgy-orderer
- The orderer certificates are already deployed
- We need the org certificate
- Register orgy in the normal ca
  ```
    fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgy --id.secret <PASSWORD> --csr.cn orgy --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/admin
  ```
- Enroll the orgy in the normal ca
  ```
    fabric-ca-client enroll -d -u https://orgx:<PASSWORD>@hlf-premise-ca:30001 --csr.cn orgy --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/orgy
  ```
  - Rename the private key to "key.pem"
- We will dispose the cryptographic material as it is in the template
- Config the kubernetes manifests and then its done
# Deploy orgz-orderer
- The orderer certificates are already deployed
- We need the org certificate
- Register orgz in the normal ca
  ```
    fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgz --id.secret <PASSWORD> --csr.cn orgz --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/admin
  ```
- Enroll the orgz in the normal ca
  ```
    fabric-ca-client enroll -d -u https://orgz:<PASSWORD>@hlf-premise-ca:30001 --csr.cn orgz --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/orgz
  ```
  - Rename the private key to "key.pem"
- We will dispose the cryptographic material as it is in the template
- We will use sftp to put the files that we created here in the worker node so we can point to that volume and run the pod in that node
# Deploy orgy-peer1-couch
- Create the necessary components in the manifest
- Since this will be closed we need to enter the cmd of the pod and execute the following:
  ```
    curl -X PUT http://admin:<PASSWORD>@orgy-peer1-couch/_users
    curl -X PUT http://admin:<PASSWORD>@orgy-peer1-couch/_replicator
    curl -X PUT http://admin:<PASSWORD>@orgy-peer1-couch/_global_changes
  ```
# Deploy orgy-peer1
- Register the peer tls certificate
  ```
    fabric-ca-client register -d -u https://hlf-premise-tls-ca:30000 --id.type peer --id.name orgy-peer1 --id.secret <PASSWORD> --csr.cn orgy-peer1 --csr.hosts "orgy-peer1,hlf-network" --csr.names "C=PT,ST=Test,L=Local,O=Test" --tls.certfiles  root-certificates/tls-root-cert.pem --mspdir ./materials/tls-cert/admin
  ```
- Enroll the peer tls certificate
  ```
    fabric-ca-client enroll -d -u https://orgy-peer1:<PASSWORD>@hlf-premise-tls-ca:30000 --id.type peer --csr.cn orgy-peer1 --csr.hosts "orgy-peer1,hlf-network" --csr.names "C=PT,ST=Test,L=Local,O=Test" --enrollment.profile tls --tls.certfiles  root-certificates/tls-root-cert.pem --mspdir ./materials/tls-cert/orgy-peer1
  ```
- Rename private key to "key.pem"
- Register the peer1 in the CA because we already registered it in the tls-ca
  ```
    fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name orgy-peer1 --id.secret <PASSWORD> --csr.cn orgy-peer1 --csr.names "C=PT,ST=Test,L=Local,O=Test"  --csr.hosts "orgy-peer1,hlf-network" --id.type peer --tls.certfiles  ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/admin
  ```
- Enroll the peer1 certificate in the CA
  ```
    fabric-ca-client enroll -d -u https://orgy-peer1:<PASSWORD>@hlf-premise-ca:30001 --csr.cn orgy-peer1 --csr.names "C=PT,ST=Test,L=Local,O=Test"  --csr.hosts "orgy-peer1,hlf-network" --id.type peer --tls.certfiles  ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/orgy-peer1
  ```
- We will dispose the cryptographic materials as it is in the template
# Create and join orderers to a channel
- Create the block using a configtx.yaml
  - We put the configtx in the orderer from orgx and we run this:
    ```
      configtxgen -profile Channel -outputBlock ../blocks/genesis_block.pb -channelID channel1
    ```
  - The block will be placed in blocks
- Now we need to join using the block using the onsadmin
  - We need to install the binary inside of the pod of the orderer (we just need to place the binary in the config file)
  - Also, we shall pass the genesis_block to the other orderers
  - After that we should be able to run the following inside of orgx orderer pod:
    ```
      ./osnadmin channel join --channelID channel1 --config-block ../blocks/genesis_block.pb -o orgx-orderer:81 --ca-file ../admin-tls-msp/tlscacerts/tls-hlf-premise-tls-ca-30000.pem --client-cert ../admin-tls-msp/signcerts/cert.pem --client-key ../admin-tls-msp/keystore/key.pem
    ```
  - orgy orderer pod:
    ```
      ./osnadmin channel join --channelID channel1 --config-block ../blocks/genesis_block.pb -o orgy-orderer:81 --ca-file ../admin-tls-msp/tlscacerts/tls-hlf-premise-tls-ca-30000.pem --client-cert ../admin-tls-msp/signcerts/cert.pem --client-key ../admin-tls-msp/keystore/key.pem
    ```
  - orgz orderer pod:
    ```
      ./osnadmin channel join --channelID channel1 --config-block ../blocks/genesis_block.pb -o orgz-orderer:81 --ca-file ../admin-tls-msp/tlscacerts/tls-hlf-premise-tls-ca-30000.pem --client-cert ../admin-tls-msp/signcerts/cert.pem --client-key ../admin-tls-msp/keystore/key.pem
    ```
# Join peers
- Firstly we need to install the peer binary on each peer
- We can do the following for each peer:
  - Then we should be able to fetch a block 
    ```
      peer channel fetch config --channelID channel1 --cafile ../admin-tls-msp/tlscacerts/tls-hlf-premise-tls-ca-30000.pem --tls  --certfile ../admin-tls-msp/signcerts/cert.pem --keyfile ../admin-tls-msp/keystore/key.pem -o orgx-orderer:80
    ```
  - Now we should set the following enviromental variables in the peer and join the peer 
    ```
        export CORE_PEER_TLS_ROOTCERT_FILE=../admin-tls-msp/tlscacerts/tls-hlf-premise-tls-ca-30000.pem
        export CORE_PEER_MSPCONFIGPATH=../admin-msp/
      peer channel join -b ./channel1_config.block
      ```
  - Now we should install the chaincode but since we have restrictions because of the container runtime that actually needs kubernetes to create the chaincode containers and not the peers we will need to install chaincode as a service
  - We can get more info in the [chaincode-as-service](./chaincode-as-service/readme.md)
  - After we checked that info of chaincode, we have the materials to make the peer listen to the chaincode
  - Now we copy that basic.tgz file into the peer config directory
  - We create the directory /build/bin, where we will place the binaries needed for a externalBuilder `detect`,`build`,`release`
  - We make the config in the core.yaml to add this external builder where we will place the path to the build scripts and the name of that build
  - Note that we should give permissions to run those scripts for the process beeing able to do so
  - Also we should note that we need `jq` installed in case we use jq in the detect binary
  - We also want to have chaincode.mode=dev
  - Finally yet with the admin env variables that we used above in place we can run the following:
    ```
      peer lifecycle chaincode install basic.tar.gz
    ```
  - The chaincode will be installed sucessfully
  - You can check if it got installed by running
    ```
      peer lifecycle chaincode queryinstalled
    ```
  - Now we should set a environment variable for the package id
    ```
      export CC_PACKAGE_ID=<PACKAGE_ID>
    ```
  - Then we can approve the chaincode for our organization (only one peer from this org need to do this)
    ```
      peer lifecycle chaincode approveformyorg -o orgx-orderer:80 --channelID channel1 --name basic --version 1.0 --package-id $CC_PACKAGE_ID --sequence 1 --cafile ../admin-tls-msp/tlscacerts/tls-hlf-premise-tls-ca-30000.pem   --tls --certfile ../admin-tls-msp/signcerts/cert.pem  --keyfile  ../admin-tls-msp/keystore/key.pem
    ```
  - This will throw a txid with sucessfull message
  - Check the commit
    ```
      peer lifecycle chaincode checkcommitreadiness --channelID channel1 --name basic --version 1.0 --sequence 1 --tls --cafile ../admin-tls-msp/tlscacerts/tls-hlf-premise-tls-ca-30000.pem  --certfile ../admin-tls-msp/signcerts/cert.pem --keyfile ../admin-tls-msp/keystore/key.pem --output json
    ```
  - Commit the chaincode after having approved in both peers
    ```
      peer lifecycle chaincode commit -o orgy-orderer:80 --channelID channel1 --name basic --version 1.0 --sequence 1 --tls --cafile ../admin-tls-msp/tlscacerts/tls-hlf-premise-tls-ca-30000.pem --peerAddresses orgx-peer1:80 --tlsRootCertFiles ../admin-tls-msp/tlscacerts/tls-hlf-premise-tls-ca-30000.pem --peerAddresses orgy-peer1:80 --tlsRootCertFiles ../admin-tls-msp/tlscacerts/tls-hlf-premise-tls-ca-30000.pem
    ```
# Creating a service for load balancing the requests in the peers
- We should create a manifest for a service of load balancing
- We should deploy metallb instances
- Refer to the [info we already created at load-balancing-with-metallb](../load-balancing-with-metallb/readme.md)
- Deploy manifest and we should be ready to go
# Creating a client to test the load balancing
- We got the client from previous projects
- We need to create a client in tls ofc
  ```
    fabric-ca-client register -d -u https://hlf-premise-ca:30001 --id.name client --id.secret <PASSWORD> --csr.cn client --csr.names "C=PT,ST=Test,L=Local,O=Test" --id.type client --tls.certfiles ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/admin
  ```
  ```
   fabric-ca-client enroll -d -u https://client:<PASSWORD>@hlf-premise-ca:30001 --csr.cn client --csr.names "C=PT,ST=Test,L=Local,O=Test" --id.type client --tls.certfiles ./root-certificates/ca-root-cert.pem --mspdir ./materials/cert/client
  ```
  - rename the private key for key.pem
- Now lets test the service.. we need to change the /etc/host to map the 192.168.1.87 to hlf-network
# Problem
- The metallb is not working so we will instead deploy a HAproxy ingress
- Install the HAproxy ingress controller
  - Download the manifest and apply it
    ```
      kubectl apply -f haproxy-ingress.hapee.yaml
    ```
  - Create a secret with our docker credentials
    ```
      kubectl create secret docker-registry regcred \
      --namespace=haproxy-controller \
      --docker-server=kubernetes-registry.haproxy.com \
      --docker-username=<KEY> --docker-password=<KEY>
    ```
# Notes
- After implementing the network with istio we can use metallb
- To use metallb we need to set the hosts using the external-ip