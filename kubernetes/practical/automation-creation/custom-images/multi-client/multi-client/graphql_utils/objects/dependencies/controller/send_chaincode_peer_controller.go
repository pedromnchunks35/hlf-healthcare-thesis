package controller

import (
	"encoding/base64"
	"multi-client/graphql_utils/templates"
	"multi-client/peerMethods"
	protoPeer "multi-client/protofiles_peer"
)

func SendChaincodePeerController(
	base64String string,
	fileName string,
	peerMethodsInterface peerMethods.PeerMethods,
	client *protoPeer.PeerServiceClient,
) (
	response *templates.SendChaincodePeerResponseNonGraphql,
	err error,
) {
	file, err := base64.StdEncoding.DecodeString(base64String)
	if err != nil {
		return nil, err
	}

	confirmation, err := peerMethodsInterface.SendChaincode(file, fileName, *client)
	if err != nil {
		return nil, err
	}

	response = &templates.SendChaincodePeerResponseNonGraphql{}
	response.Response.Message = confirmation.Message
	response.Response.Status = int(confirmation.Status)
	return response, nil
}
