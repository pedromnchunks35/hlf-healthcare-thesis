rm -f -r ./orgx-orderer/ledger-vault/*
rm -f -r ./orgx-orderer/etcdraft-wal/*
rm -f -r ./orgx-orderer/snapshot/*
rm -f -r ./orgx-orderer/blocks/*
rm -f -r ./orgx-peer1/blocks/*
rm -f -r ./orgx-peer1/shards/*
rm -f -r ./orgx-peer1/chaincode/*
rm -f -r ./orgx-peer1/data-vault/*
rm -f -r ./orgx-peer1/snapshots/*
find ./orgx-peer1-couch/ ! -name 'init.sh' -type f -exec rm -f {} +
rm -f -r ./orgx-peer1-couch/.delete
rm -f -r ./orgy-peer1/blocks/*
rm -f -r ./orgy-peer1/shards/*
rm -f -r ./orgy-peer1/chaincode/*
rm -f -r ./orgy-peer1/data-vault/*
rm -f -r ./orgy-peer1/snapshots/*
find ./orgy-peer1-couch/ ! -name 'init.sh' -type f -exec rm -f {} +
rm -f -r ./orgy-peer1-couch/.delete
rm -f -r ./orgy-orderer/ledger-vault/*
rm -f -r ./orgy-orderer/etcdraft-wal/*
rm -f -r ./orgy-orderer/snapshot/*
rm -f -r ./orgy-orderer/blocks/*
rm -f -r ./orgz-orderer/ledger-vault/*
rm -f -r ./orgz-orderer/etcdraft-wal/*
rm -f -r ./orgz-orderer/snapshot/*
rm -f -r ./orgz-orderer/blocks/*

