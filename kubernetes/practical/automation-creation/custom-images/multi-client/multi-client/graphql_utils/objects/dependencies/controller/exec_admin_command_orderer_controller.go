package controller

import (
	"fmt"
	"multi-client/graphql_utils/templates"
	"multi-client/ordererMethods"
	protoOrderer "multi-client/protofiles_orderer"
)

func ExecAdminCommandOrdererController(
	arguments []interface{},
	client protoOrderer.OrdererGrpcServerClient,
	ordererMethodsInterface ordererMethods.OrdererMethods,
) (response *templates.ExecAdminCommandOrdererResponseNonGraphql, err error) {
	var argumentsFinal []string
	for _, argument := range arguments {
		argumentString, ok := argument.(string)
		if !ok {
			return nil, fmt.Errorf("block name is not a string")
		}
		argumentsFinal = append(argumentsFinal, argumentString)
	}

	res, err := ordererMethodsInterface.ExecAdminCommand(argumentsFinal, client)
	if err != nil {
		return nil, err
	}

	response = &templates.ExecAdminCommandOrdererResponseNonGraphql{}
	response.Response = res
	return response, nil
}
