package controller

import (
	"fmt"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	v1 "k8s.io/api/apps/v1"
)

const peerDeploymentsQuery = "type-component=peer"

const pageNumberOfNodesAliveController = 0

const sizeNumberOfNodesAliveController = 10000

const peerDeploymentQueryErrorMessage = "error getting the deployments"

func Test_givenErrorInGettingDeployments_whenNumberOfNodesAliveController_thenError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	mockKubernetesClient := mocks.NewMockKubernetesConnection(mockController)

	mockKubernetesClient.EXPECT().GetDeployments(peerDeploymentsQuery, pageNumberOfNodesAliveController, sizeNumberOfNodesAliveController).Return(
		nil, fmt.Errorf(""),
	)

	res, err := controller.NumberOfNodesAliveController(mockKubernetesClient)

	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), peerDeploymentQueryErrorMessage)
}

func Test_givenNoDeployments_whenNumberOfNodesAliveController_thenReturnZero(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	mockKubernetesClient := mocks.NewMockKubernetesConnection(mockController)

	deployments := &v1.DeploymentList{
		Items: []v1.Deployment{},
	}
	mockKubernetesClient.EXPECT().GetDeployments(peerDeploymentsQuery, pageNumberOfNodesAliveController, sizeNumberOfNodesAliveController).Return(deployments, nil)

	res, err := controller.NumberOfNodesAliveController(mockKubernetesClient)
	assert.Nil(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, res.Result, 0)
}

func Test_givenOneDeploymentWithAvailableReplicasZero_whenNumberOfNOdesAliveController_thenReturnZero(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	mockKubernetesClient := mocks.NewMockKubernetesConnection(mockController)

	deployments := &v1.DeploymentList{
		Items: []v1.Deployment{
			{
				Status: v1.DeploymentStatus{
					AvailableReplicas: 0,
				},
			},
		},
	}
	mockKubernetesClient.EXPECT().GetDeployments(peerDeploymentsQuery, pageNumberOfNodesAliveController, sizeNumberOfNodesAliveController).Return(deployments, nil)

	res, err := controller.NumberOfNodesAliveController(mockKubernetesClient)
	assert.Nil(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, res.Result, 0)
}

func Test_givenOneDeploymentWithAvailableReplicasOne_whenNumberOfNOdesAliveController_thenReturnZero(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	mockKubernetesClient := mocks.NewMockKubernetesConnection(mockController)

	deployments := &v1.DeploymentList{
		Items: []v1.Deployment{
			{
				Status: v1.DeploymentStatus{
					AvailableReplicas: 1,
				},
			},
		},
	}
	mockKubernetesClient.EXPECT().GetDeployments(peerDeploymentsQuery, pageNumberOfNodesAliveController, sizeNumberOfNodesAliveController).Return(deployments, nil)

	res, err := controller.NumberOfNodesAliveController(mockKubernetesClient)
	assert.Nil(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, res.Result, 1)
}
