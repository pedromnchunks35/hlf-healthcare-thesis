package controller

import (
	"multi-client/graphql_utils/templates"
	"multi-client/ordererMethods"
	protoOrderer "multi-client/protofiles_orderer"
)

func ListBlocksOrdererController(
	ordererMethodsInterface ordererMethods.OrdererMethods,
	client protoOrderer.OrdererGrpcServerClient,
) (
	response *templates.ListBlocksOrdererResponseNonGraphql,
	err error,
) {
	res, err := ordererMethodsInterface.ListBlocks(client)
	if err != nil {
		return nil, err
	}

	response = &templates.ListBlocksOrdererResponseNonGraphql{}
	response.Response = res
	return response, nil
}
