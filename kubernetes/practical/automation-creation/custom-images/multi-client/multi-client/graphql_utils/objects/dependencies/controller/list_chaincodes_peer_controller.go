package controller

import (
	"multi-client/graphql_utils/templates"
	"multi-client/peerMethods"
	protoPeer "multi-client/protofiles_peer"
)

func ListChaincodesPeerController(
	peerMethodsInterface peerMethods.PeerMethods,
	client protoPeer.PeerServiceClient,
) (
	response *templates.ListChaincodesPeerResponseNonGraphql,
	err error,
) {
	res, err := peerMethodsInterface.ListChaincodes(client)
	if err != nil {
		return nil, err
	}

	response = &templates.ListChaincodesPeerResponseNonGraphql{}
	response.Response = res
	return response, nil
}
