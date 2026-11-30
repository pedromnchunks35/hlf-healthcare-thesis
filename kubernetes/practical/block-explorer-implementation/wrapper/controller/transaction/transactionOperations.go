package transaction

import (
	"fmt"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-protos-go-apiv2/common"
	"github.com/hyperledger/fabric-protos-go-apiv2/msp"
	"github.com/hyperledger/fabric-protos-go-apiv2/peer"
	"google.golang.org/protobuf/proto"
)

/*
* @param _tx_id, the tx id
* @param _gateway, gateway to connect to the peer
* @param _channel_name, channel to use
* @return protobuf bytes that must be converted to &peer.ProcessedTransaction
 */
func Evaluate_tx_id(_tx_id string, _gateway *client.Gateway, _channel_name string) (tx_bytes []byte, err error) {
	channel := _gateway.GetNetwork(_channel_name)
	contract := channel.GetContract("qscc")
	//? Evaluate the txId received
	tx_bytes, err = contract.EvaluateTransaction("GetTransactionByID", _channel_name, _tx_id)
	if err != nil {
		return nil, fmt.Errorf("error evaluating the txId %v with error %v", _tx_id, err)
	}
	return tx_bytes, err
}

/*
* @param _tx_bytes, byte representation in protobuf of peer.ProcessedTransaction (transaction)
* @return peer.ProcessedTransaction or error
 */
func Bytes_to_hlf_peer_processed_transaction(_tx_bytes []byte) (main_body *peer.ProcessedTransaction, err error) {
	main_body = &peer.ProcessedTransaction{}
	err = proto.Unmarshal(_tx_bytes, main_body)
	return main_body, err
}

/*
* @param _bytes_, byte representation in protobuf of peer.ProcessedTransaction (transaction) -> common.Envelope (TransactionEnvelope) -> common.Payload (Payload)
* @return common.Payload or error
 */
func Bytes_to_hlf_common_payload(_common_payload_bytes []byte) (common_payload *common.Payload, err error) {
	common_payload = &common.Payload{}
	err = proto.Unmarshal(_common_payload_bytes, common_payload)
	return common_payload, err
}

/*
* @param _bytes_, byte representation in protobuf of peer.ProcessedTransaction (transaction) -> common.Envelope (TransactionEnvelope) -> common.Payload (Payload) -> common.Header (Header) -> common.SignatureHeader (SignatureHeader)
* @return common.SignatureHeader or error
 */
func Bytes_to_hlf_common_signature_header(_common_signature_header_bytes []byte) (common_signature_header *common.SignatureHeader, err error) {
	common_signature_header = &common.SignatureHeader{}
	err = proto.Unmarshal(_common_signature_header_bytes, common_signature_header)
	return common_signature_header, err
}

/*
* @param _msp_serialized_identity_bytes, byte representation in protobuf of peer.ProcessedTransaction (transaction) -> common.Envelope (TransactionEnvelope) -> common.Payload (Payload) -> common.Header (Header) -> common.SignatureHeader (SignatureHeader) -> msp.SerializedIdentity (Creator)
* It can also be peer.ProcessedTransaction (transaction) -> common.Envelope (TransactionEnvelope) -> common.Payload (Payload) -> peer.Transaction (data) -> []*peer.TransactionAction (Actions) -> *peer.ChaincodeActionPayload (action) -> []*peer.Endorsement (Endorsements) -> *peerEndorsement (Endorsement)
* @return msp.SerializedIdentity or error
 */
func Bytes_to_hlf_msp_serialized_identity(_msp_serialized_identity_bytes []byte) (msp_serialized_identity *msp.SerializedIdentity, err error) {
	msp_serialized_identity = &msp.SerializedIdentity{}
	err = proto.Unmarshal(_msp_serialized_identity_bytes, msp_serialized_identity)
	return msp_serialized_identity, err
}

/*
* @param _peer_transaction_bytes, byte representation in protobuf of peer.ProcessedTransaction (transaction) -> common.Envelope (TransactionEnvelope) -> common.Payload (Payload) -> peer.Transaction (data)
* @return peer.Transaction or error
 */
func Bytes_to_hlf_peer_transaction(_peer_transaction_bytes []byte) (peer_transaction *peer.Transaction, err error) {
	peer_transaction = &peer.Transaction{}
	err = proto.Unmarshal(_peer_transaction_bytes, peer_transaction)
	return peer_transaction, err
}

/*
* @param _peer_chaincode_action_payload_bytes , byte representation in protobuf of peer.ProcessedTransaction (transaction) -> common.Envelope (TransactionEnvelope) -> common.Payload (Payload) -> peer.Transaction (data) -> []*peer.TransactionAction (Actions) -> *peer.ChaincodeActionPayload (Action)
* @return peer.ChaincodeActionPayload or error
 */
func Bytes_to_hlf_peer_chaincode_action_payload(_peer_chaincode_action_payload_bytes []byte) (peer_chaincode_action_payload *peer.ChaincodeActionPayload, err error) {
	peer_chaincode_action_payload = &peer.ChaincodeActionPayload{}
	err = proto.Unmarshal(_peer_chaincode_action_payload_bytes, peer_chaincode_action_payload)
	return peer_chaincode_action_payload, err
}

/*
* @param _peer_chaincode_proposal_payload , byte representation in protobuf of peer.ProcessedTransaction (transaction) -> common.Envelope (TransactionEnvelope) -> common.Payload (Payload) -> peer.Transaction (data) -> []*peer.TransactionAction (Actions) -> *peer.ChaincodeActionPayload (Action) -> *peer.ChaincodeProposalPayload (ChaincodeProposalPayload)
* @return peer.ChaincodeProposalPayload or error
 */
func Bytes_to_hlf_peer_chaincode_proposal_payload(_peer_chaincode_proposal_payload_bytes []byte) (peer_chaincode_proposal_payload *peer.ChaincodeProposalPayload, err error) {
	peer_chaincode_proposal_payload = &peer.ChaincodeProposalPayload{}
	err = proto.Unmarshal(_peer_chaincode_proposal_payload_bytes, peer_chaincode_proposal_payload)
	return peer_chaincode_proposal_payload, err
}

/*
* @param _peer_chaincode_invocation_spec , byte representation in protobuf of peer.ProcessedTransaction (transaction) -> common.Envelope (TransactionEnvelope) -> common.Payload (Payload) -> peer.Transaction (data) -> []*peer.TransactionAction (Actions) -> *peer.ChaincodeActionPayload (Action) -> *peer.ChaincodeProposalPayload (ChaincodeProposalPayload) -> *peer.ChaincodeInvocationSpec(Input)
* @return peer.ChaincodeInvocationSpec or error
 */
func Bytes_to_hlf_peer_chaincode_invocation_spec(_peer_chaincode_invocation_spec_bytes []byte) (peer_chaincode_invocation_spec *peer.ChaincodeInvocationSpec, err error) {
	peer_chaincode_invocation_spec = &peer.ChaincodeInvocationSpec{}
	err = proto.Unmarshal(_peer_chaincode_invocation_spec_bytes, peer_chaincode_invocation_spec)
	return peer_chaincode_invocation_spec, err
}

/*
* @param _common_channel_header_bytes , byte representation in protobuf of peer.ProcessedTransaction (transaction) -> common.Envelope (TransactionEnvelope) -> common.Payload (Payload) -> *common.Header (Header) -> *common.ChannelHeader (ChannelHeader)
* @return common.ChannelHeader or error
 */
func Bytes_to_hlf_common_channel_header(_common_channel_header_bytes []byte) (common_channel_header *common.ChannelHeader, err error) {
	common_channel_header = &common.ChannelHeader{}
	err = proto.Unmarshal(_common_channel_header_bytes, common_channel_header)
	return common_channel_header, err
}
