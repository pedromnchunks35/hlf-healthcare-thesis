package controller

import (
	"multi-client/graphql_utils/templates"
	"multi-client/ordererMethods"
	protoOrderer "multi-client/protofiles_orderer"
)

func RemoveBlocksOrdererController(
	blockNamesFinal []string,
	ordererMethodsInterface ordererMethods.OrdererMethods,
	client protoOrderer.OrdererGrpcServerClient,
) (
	response *templates.RemoveBlocksOrdererResponseNonGraphql,
	err error,
) {
	confirmation, err := ordererMethodsInterface.RemoveBlocks(blockNamesFinal, client)
	if err != nil {
		return nil, err
	}

	response = &templates.RemoveBlocksOrdererResponseNonGraphql{}
	response.Confirmation.Message = confirmation.Message
	response.Confirmation.Status = int(confirmation.Status)
	return response, nil
}
