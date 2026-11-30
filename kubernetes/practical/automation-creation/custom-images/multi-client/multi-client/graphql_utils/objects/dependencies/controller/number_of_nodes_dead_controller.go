package controller

import (
	"fmt"
	"multi-client/graphql_utils/templates"
	"multi-client/kubernetesConnection"
)

const peerDeploymentQuery = "type-component=peer"

const errorGettingDeployments = "error getting the deployments %v"

func NumberOfNodesDeadController(connectionInterface kubernetesConnection.KubernetesConnection) (
	response *templates.NumberOfSomethingNonGraphql,
	err error,
) {
	deployments, err := connectionInterface.GetDeployments(peerDeploymentQuery, 0, 10000)
	if err != nil {
		return nil, fmt.Errorf(errorGettingDeployments, err)
	}

	deadDeployments := 0
	for _, deployment := range deployments.Items {
		if deployment.Status.AvailableReplicas == 0 {
			deadDeployments++
		}
	}
	return &templates.NumberOfSomethingNonGraphql{Result: deadDeployments}, nil
}
