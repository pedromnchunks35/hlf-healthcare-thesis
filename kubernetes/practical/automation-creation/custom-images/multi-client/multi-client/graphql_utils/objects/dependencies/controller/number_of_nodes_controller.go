package controller

import (
	"fmt"
	"multi-client/graphql_utils/templates"
	"multi-client/kubernetesConnection"
)

const servicePeerQuery = "type-component=peer"

const errorGetingServices = "error getting the services %s"

func NumberOfNodesController(connectionInterface kubernetesConnection.KubernetesConnection) (
	response *templates.NumberOfSomethingNonGraphql,
	err error,
) {
	services, err := connectionInterface.GetServices(servicePeerQuery, 0, 10000)
	if err != nil {
		return nil, fmt.Errorf(errorGetingServices, err)
	}

	count := len(services.Items)
	return &templates.NumberOfSomethingNonGraphql{Result: count}, nil
}
