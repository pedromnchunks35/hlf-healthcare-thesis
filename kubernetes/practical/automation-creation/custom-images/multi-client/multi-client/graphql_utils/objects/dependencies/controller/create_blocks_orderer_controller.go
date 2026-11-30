package controller

import (
	"multi-client/graphql_utils/templates"
	"multi-client/ordererMethods"
	protoOrderer "multi-client/protofiles_orderer"
)

func CreateBlocksOrdererController(
	fileName string,
	channelName string,
	byteArray []byte,
	client protoOrderer.OrdererGrpcServerClient,
	ordererMethodsInterface ordererMethods.OrdererMethods,
) (response *templates.CreateBlocksOrdererResponseNonGraphql, err error) {
	confirmation, err := ordererMethodsInterface.CreateBlock(
		byteArray,
		fileName,
		channelName,
		client)
	if err != nil {
		return nil, err
	}

	response = &templates.CreateBlocksOrdererResponseNonGraphql{}
	response.Response.Message = confirmation.Message
	response.Response.Status = int(confirmation.Status)
	return response, nil
}
