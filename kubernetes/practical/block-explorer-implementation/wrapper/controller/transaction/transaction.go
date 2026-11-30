package transaction

import (
	"fmt"
	"hlf-block-explorer/models"

	"github.com/hyperledger/fabric-gateway/pkg/client"
)

func Wrapper_transaction_controller(_gateway *client.Gateway, _block_number int, _txs_ids []string, _channel_name string) (db_models_transactions []*models.Transaction, err error) {
	for i := 0; i < len(_txs_ids); i++ {
		//? Getting single tx id
		tx_id := _txs_ids[i]

		//? Grabbing db model and adding the block number
		single_db_model_transaction := &models.Transaction{}
		single_db_model_transaction.Block_number = _block_number

		//? Getting main body bytes (Processed transaction)
		processed_transaction_bytes, err := Evaluate_tx_id(tx_id, _gateway, _channel_name)

		if err != nil {
			return nil, fmt.Errorf("error evaluating the txId %v with error %v", tx_id, err)
		}
		processed_transaction, err := Bytes_to_hlf_peer_processed_transaction(processed_transaction_bytes)
		if err != nil {
			return nil, fmt.Errorf("error unmarshling the protobuf format object for the main_body for the txId %v with error %v", tx_id, err)
		}

		//? Getting the payload
		payload_bytes := processed_transaction.TransactionEnvelope.Payload
		payload, err := Bytes_to_hlf_common_payload(payload_bytes)
		if err != nil {
			return nil, fmt.Errorf("error getting the ProcessedTransaction->TransactionEnvelope->Payload for the txId %v with error %v", tx_id, err)
		}

		//? Getting the creator of the transaction
		//! Getting the signature header
		signature_header_bytes := payload.Header.SignatureHeader
		signature_header, err := Bytes_to_hlf_common_signature_header(signature_header_bytes)
		if err != nil {
			return nil, fmt.Errorf("error getting the ProcessedTransaction->TransactionEnvelope->Payload->Header->SignatureHeader for the txId %v with error %v", tx_id, err)
		}
		//! Getting the creator itself
		creator_bytes := signature_header.Creator
		creator, err := Bytes_to_hlf_msp_serialized_identity(creator_bytes)
		if err != nil {
			return nil, fmt.Errorf("error getting the ProcessedTransaction->TransactionEnvelope->Payload->Header->SignatureHeader->Creator for the txId %v with error %v", tx_id, err)
		}
		//! Adding the creator to the single db
		single_db_model_transaction.Creator = &models.Creator{
			Msp_id:   creator.Mspid,
			Id_bytes: string(creator.IdBytes),
		}

		//? Getting the endorsements
		//! Getting peer.transaction (which is supposely payload data)
		transaction_bytes := payload.Data
		transaction, err := Bytes_to_hlf_peer_transaction(transaction_bytes)
		if err != nil {
			return nil, fmt.Errorf("error getting the ProcessedTransaction->TransactionEnvelope->Payload->Data for the txId %v with error %v", tx_id, err)
		}
		//! Getting actions
		actions := transaction.Actions
		for j := 0; j < len(actions); j++ {
			action := actions[j]
			//! Getting payload of chaincode (supposely the action itself because we are getting its payload)
			chaincode_action_payload_bytes := action.Payload
			chaincode_action_payload, err := Bytes_to_hlf_peer_chaincode_action_payload(chaincode_action_payload_bytes)
			if err != nil {
				return nil, fmt.Errorf("error getting the ProcessedTransaction->TransactionEnvelope->Payload->Data->payload->actions[%v]->action from txid %v with error %v", j, tx_id, err)
			}
			//! Getting the endorsements themselfs
			endorsements := chaincode_action_payload.Action.Endorsements
			for k := 0; k < len(endorsements); k++ {
				endorsement := endorsements[k]
				//! Getting the creator
				endorser_bytes := endorsement.Endorser
				endorser, err := Bytes_to_hlf_msp_serialized_identity(endorser_bytes)
				if err != nil {
					return nil, fmt.Errorf("error getting the ProcessedTransaction->TransactionEnvelope->Payload->Data->payload->actions[%v]->action->Endorsements[%v] from txid %v with error %v", j, k, tx_id, err)
				}
				//! Adding the endorser
				single_db_model_transaction.Endorsements = append(single_db_model_transaction.Endorsements,
					&models.Endorsement{
						Creator: &models.Creator{
							Msp_id:   endorser.Mspid,
							Id_bytes: string(endorser.IdBytes),
						},
					},
				)
			}

			//? Getting the Operation itself
			//! Getting the proposal payload
			chaincode_invocation_spec_bytes := chaincode_action_payload.ChaincodeProposalPayload
			chaincode_invocation_spec, err := Bytes_to_hlf_peer_chaincode_invocation_spec(chaincode_invocation_spec_bytes)
			if err != nil {
				return nil, fmt.Errorf("error getting the ProcessedTransaction->TransactionEnvelope->Payload->Data->payload->actions[%v]->action->chaincode_proposal_payload->Input from txid %v with error %v", j, tx_id, err)
			}

			//! Grab the inputs
			chaincode_spec := chaincode_invocation_spec.ChaincodeSpec
			args := []*models.Operation_arg{}
			if chaincode_spec != nil && chaincode_spec.Input != nil {
				for l := 0; len(chaincode_spec.Input.Args) < l; l++ {
					arg := chaincode_spec.Input.Args[l]
					args = append(args,
						&models.Operation_arg{
							Argument: string(arg),
						})
				}
				//! Put them in the db dto
				single_db_model_transaction.Operation = &models.Operation{
					Chaincode: &models.Chaincode{
						Chaincode_id: chaincode_spec.ChaincodeId.Name,
					},
					Chaincode_type: chaincode_spec.Type.String(),
					Operation_args: args,
				}
			}
		}

		//? Getting the payload
		single_db_model_transaction.Payload = string(processed_transaction.TransactionEnvelope.Payload)

		//? Getting the timestamp
		//!Getting the header
		channel_header_bytes := payload.Header.ChannelHeader
		channel_header, err := Bytes_to_hlf_common_channel_header(channel_header_bytes)
		if err != nil {
			return nil, fmt.Errorf("error getting the ProcessedTransaction->TransactionEnvelope->payload->Header->ChannelHeader from txId %v with error %v", tx_id, err)
		}
		single_db_model_transaction.Timestamp = int(channel_header.Timestamp.Seconds)

		//? Getting tx id
		single_db_model_transaction.Tx_id = tx_id

		//? Getting the tx_validation_type
		single_db_model_transaction.Tx_validation_type = &models.Tx_validation_type{
			Id: int(processed_transaction.ValidationCode),
		}

		//? Getting the type of transaction
		single_db_model_transaction.Type_transaction = &models.Type_transaction{
			Id: int(channel_header.Type),
		}

		//? Adding the object to the array
		db_models_transactions = append(db_models_transactions, single_db_model_transaction)
	}
	return db_models_transactions, err
}
