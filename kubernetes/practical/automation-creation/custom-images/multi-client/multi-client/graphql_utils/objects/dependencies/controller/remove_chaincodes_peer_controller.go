package controller

import (
	"multi-client/graphql_utils/templates"
	"multi-client/peerMethods"
	protoPeer "multi-client/protofiles_peer"
)

func RemoveChaincodesPeerController(
	chaincodeNamesFinal []string,
	peerMethodsInterface peerMethods.PeerMethods,
	client protoPeer.PeerServiceClient,
) (
	response *templates.RemoveChaincodesPeerResponseNonGraphql,
	err error,
) {
	confirmation, err := peerMethodsInterface.RemoveChaincodes(chaincodeNamesFinal, client)
	if err != nil {
		return nil, err
	}

	response = &templates.RemoveChaincodesPeerResponseNonGraphql{}
	response.Response.Message = confirmation.Message
	response.Response.Status = int(confirmation.Status)
	return response, nil
}
