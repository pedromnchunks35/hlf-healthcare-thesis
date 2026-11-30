package controller

import (
	"fmt"
	"multi-client/graphql_utils/templates"
	"multi-client/peerMethods"
	protoPeer "multi-client/protofiles_peer"
)

func ExecAdminCommandPeerController(
	arguments []interface{},
	peerMethodsInterface peerMethods.PeerMethods,
	client protoPeer.PeerServiceClient,
) (response *templates.ExecAdminCommandPeerResponseNonGraphql, err error) {
	var argumentsFinal []string
	for _, argument := range arguments {
		argumentString, ok := argument.(string)
		if !ok {
			return nil, fmt.Errorf("block name is not a string")
		}
		argumentsFinal = append(argumentsFinal, argumentString)
	}

	res, err := peerMethodsInterface.ExecPeerCommand(argumentsFinal, client)
	if err != nil {
		return nil, err
	}

	response = &templates.ExecAdminCommandPeerResponseNonGraphql{}
	response.Response.Message = res
	response.Response.Status = 1
	return response, nil
}
