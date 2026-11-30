# Digging the correct format for the payload inside of the transaction
```
{
    "ProcessedTransaction":{
        //? *common.Envelope
        "TransactionEnvelope":{
          //? *common.Payload
          "Payload":{
            //? *common.Header
            "Header":{
              //? *common.ChannelHeader
              "ChannelHeader":{

              },
              //? *common.SignatureHeader
              "SignatureHeader":{
                //? *msp.SerializedIdentity
                "Creator": {

                }
              }
            },
            //? *peer.Transaction
            "Data":[
              //? *peer.TransactionAction
              {
                "header":{}
                //? *peer.ChaincodeActionPayload
                "payload":{
                  //? *peer.ChaincodeEndorsedAction
                  "action": {
                    //? *peer.Endorsement
                    "endorsements":{

                    }
                  }
                }
              }
            ]
            }
          },
          //? int32
         "ValidationCode": 0
        }
}
```
Output:
```
{
  ProcessTransaction: {
    transactionEnvelope: {
      payload: {
        header: {
          channel_header: {
            type: ...,
            version:...,
            timestamp:{
              seconds: ...,
              nanos: ...,
            },
            channel_id: ...,
            tx_id:...,
            epoch:... (does not appear),
            extension: (not solved)
            TlsCertHash: ... (does not appear)
          },
          signature_header:{
            creator: {
              mspid:...,
              id_bytes:...
            },
            nonce: (not solved)
          }
        },
        data: {
             payload: {
              actions: [
                {
                  header: {
                    channel_header: { (THIS MAY BE WRONG BECAUSE I USED *common.ChannelHeader)
                      1: ...,
                      2: ...
                    },
                  signature_header: (not solved)
                  },
                  payload: {
                    chaincode_proposal_payload: {
                      input: {
                        chaincode_spec: {
                          chaincode_id: {
                            name: ...
                          },
                          input: {
                            args: [
                              {
                                ...
                              },
                              ...
                            ]
                          }
                        }
                      },
                      transient_map: (map)
                    },
                    action: {
                      proposal_response_payload: {
                        proposal_hash: (not solved),
                        extension: (not solved)
                      },
                      Endorsements: [
                        {
                          endorser: {
                            mspid: ...,
                            id_bytes: ...
                          }
                          signature: (not solved)
                        },
                        ...
                      ]
                    }
                  }
                },
                ...
              ],
             }
            ...
        }
      },
      signature: (not solved)
    },
    validationCode: ...
  }
} 
``` 
# ENVIRONMENT VARIABLES
- BLOCK_EXPLORER_DB_HOST
- BLOCK_EXPLORER_DB_PORT
- BLOCK_EXPLORER_DB_USER
- BLOCK_EXPLORER_DB_PASSWORD
- BLOCK_EXPLORER_DB_NAME