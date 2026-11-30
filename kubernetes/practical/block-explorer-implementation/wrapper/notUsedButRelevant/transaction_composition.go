package notUsedButRelevant

import (
	"fmt"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-protos-go-apiv2/common"
	"github.com/hyperledger/fabric-protos-go-apiv2/msp"
	"github.com/hyperledger/fabric-protos-go-apiv2/peer"
	"google.golang.org/protobuf/proto"
)

func Test(gateway *client.Gateway) {
	test := gateway.GetNetwork("channel1")
	qscc := test.GetContract("qscc")
	res, err := qscc.EvaluateTransaction("GetTransactionByID", "channel1", "30c860cd637a082bcc55e7f054c29c18f3988dd919e7bc6d52ed86ffef25cd16")
	if err != nil {
		fmt.Printf("Error %v", err)
	}
	//? FULL STRUCTURE
	new_structure := &peer.ProcessedTransaction{}
	err = proto.Unmarshal(res, new_structure)
	if err != nil {
		fmt.Printf("Error %v", err)
	}
	fmt.Printf("\n This is the ProcessesTransaction %v \n \n", new_structure)
	//? PAYLOAD STRUCTURE
	payload := &common.Payload{}
	err = proto.Unmarshal(new_structure.TransactionEnvelope.Payload, payload)
	if err != nil {
		fmt.Printf("Error %v", err)
	}
	fmt.Printf("\n This is the payload: %v \n \n", payload)

	//? Inside of the payload structure
	channel_header := &common.ChannelHeader{}
	err = proto.Unmarshal(payload.Header.ChannelHeader, channel_header)
	if err != nil {
		fmt.Printf("Error %v", err)
	}
	fmt.Printf("\n This is the channel header: %v \n \n", channel_header)

	signature_header := &common.SignatureHeader{}
	err = proto.Unmarshal(payload.Header.SignatureHeader, signature_header)
	if err != nil {
		fmt.Printf("Error %v", err)
	}
	fmt.Printf("\n This is the signature header: %v \n \n", signature_header)

	payload_data := &peer.Transaction{}
	err = proto.Unmarshal(payload.Data, payload_data)
	if err != nil {
		fmt.Printf("Error %v", err)
	}
	fmt.Printf("\n This is the data field from payload: %v \n \n", payload_data)

	//? Inside of signature header
	creator := &msp.SerializedIdentity{}
	err = proto.Unmarshal(signature_header.Creator, creator)
	if err != nil {
		fmt.Printf("Error %v", err)
	}
	fmt.Printf("\n This is the creator: %v \n \n", creator)

	//? Inside of payload_data
	for i := 0; i < len(payload_data.Actions); i++ {

		//? action structure
		action := &peer.ChaincodeActionPayload{}
		err = proto.Unmarshal(payload_data.Actions[i].Payload, action)
		if err != nil {
			fmt.Printf("Error %v", err)
		}
		fmt.Printf("\n This is the chaincode action payload: %v \n \n", action)

		//? action header
		action_header := &common.Header{}
		err = proto.Unmarshal(payload_data.Actions[i].Header, action_header)
		if err != nil {
			fmt.Printf("Error %v", err)
		}
		fmt.Printf("\n This is the header of a single action: %v \n \n", action_header)

		//? action header channel header
		action_header_channel_header := &common.ChannelHeader{}
		err = proto.Unmarshal(action_header.ChannelHeader, action_header_channel_header)
		if err != nil {
			fmt.Printf("Error %v", err)
		}
		fmt.Printf("\n This is the channel header of a action header %v \n \n", action_header_channel_header)
		//? action header signature header
		action_header_signature_header := &common.SignatureHeader{}
		err = proto.Unmarshal(action_header.SignatureHeader, action_header_signature_header)
		if err != nil {
			fmt.Printf("Error %v", err)
		}
		fmt.Printf("\n This is the signature header of a action header %v \n \n", action_header_signature_header)

		//? Creator of the action header signature header
		action_header_signature_header_creator := &msp.SerializedIdentity{}
		err = proto.Unmarshal(action_header_signature_header.Creator, action_header_signature_header_creator)
		if err != nil {
			fmt.Printf("Error %v", err)
		}
		fmt.Printf("\n This is the creator of the action header signature header: %v \n \n", action_header_signature_header_creator)

		chaincode_proposal_payload := &peer.ChaincodeProposalPayload{}
		err = proto.Unmarshal(action.ChaincodeProposalPayload, chaincode_proposal_payload)
		if err != nil {
			fmt.Printf("Error %v", err)
		}
		fmt.Printf("\n This is the chaincode_proposal_payload %v \n \n", chaincode_proposal_payload)

		//? inputs for the chaincode proposal payload
		inputs_chaincode_proposal_payload := &peer.ChaincodeInvocationSpec{}
		err = proto.Unmarshal(chaincode_proposal_payload.Input, inputs_chaincode_proposal_payload)
		if err != nil {
			fmt.Printf("Error %v", err)
		}
		fmt.Printf("\n This is the inputs for the chaincode_proposal_payload %v \n \n", inputs_chaincode_proposal_payload)

		//? Action proposal_response_payload
		proposal_response_payload := &peer.ProposalResponsePayload{}
		err = proto.Unmarshal(action.Action.ProposalResponsePayload, proposal_response_payload)
		if err != nil {
			fmt.Printf("Error %v", err)
		}
		fmt.Printf("\n THis is the proposal response payload from the action %v \n \n", proposal_response_payload)
		//? endorsements
		for j := 0; j < len(action.Action.Endorsements); j++ {
			endorsement := &msp.SerializedIdentity{}
			err = proto.Unmarshal(action.Action.Endorsements[j].Endorser, endorsement)
			if err != nil {
				fmt.Printf("Error %v", err)
			}
			fmt.Printf("\n Endorser inside of the chaincode action: %v \n \n", endorsement)
		}
	}
}
