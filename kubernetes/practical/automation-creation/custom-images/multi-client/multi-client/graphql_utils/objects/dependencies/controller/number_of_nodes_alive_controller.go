package controller

import (
	"fmt"
	"multi-client/graphql_utils/templates"
	"multi-client/kubernetesConnection"

	v1 "k8s.io/api/apps/v1"
)

const peerDeploymentsQuery = "type-component=peer"

const peerDeploymentQueryErrorMessage = "error getting the deployments %v"

func NumberOfNodesAliveController(connectionInterface kubernetesConnection.KubernetesConnection) (
	response *templates.NumberOfSomethingNonGraphql,
	err error,
) {
	deployments, err := getPeerDeployments(connectionInterface)
	if err != nil {
		return nil, err
	}

	aliveDeployments := getNumberOfDeployments(deployments)

	return &templates.NumberOfSomethingNonGraphql{Result: aliveDeployments}, nil
}

func getNumberOfDeployments(deployments *v1.DeploymentList) int {
	aliveDeployments := 0
	for _, deployment := range deployments.Items {
		if deployment.Status.AvailableReplicas > 0 {
			aliveDeployments++
		}
	}
	return aliveDeployments
}

func getPeerDeployments(connectionInterface kubernetesConnection.KubernetesConnection) (*v1.DeploymentList, error) {
	deployments, err := connectionInterface.GetDeployments(peerDeploymentsQuery, 0, 10000)
	if err != nil {
		return nil, fmt.Errorf(peerDeploymentQueryErrorMessage, err)
	}
	return deployments, nil
}
