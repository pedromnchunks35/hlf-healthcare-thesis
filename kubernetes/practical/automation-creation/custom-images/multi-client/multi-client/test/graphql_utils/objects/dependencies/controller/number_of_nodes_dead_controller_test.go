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

const peerDeploymentQuery = "type-component=peer"

const errorGettingDeployments = "error getting the deployments"

func Test_givenErrorGettingDeployments_whenNumberOfNodesDeadController_thenException(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesConnectionMock := mocks.NewMockKubernetesConnection(mockController)

	kubernetesConnectionMock.EXPECT().GetDeployments(peerDeploymentQuery, 0, 10000).Return(
		nil, fmt.Errorf(""),
	)

	res, err := controller.NumberOfNodesDeadController(kubernetesConnectionMock)
	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), errorGettingDeployments)
}

func Test_givenNoDeployments_whenNumberOfNodesDeadController_thenReturnZero(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesConnectionMock := mocks.NewMockKubernetesConnection(mockController)

	kubernetesConnectionMock.EXPECT().GetDeployments(peerDeploymentQuery, 0, 10000).Return(
		&v1.DeploymentList{
			Items: []v1.Deployment{},
		}, nil,
	)

	res, err := controller.NumberOfNodesDeadController(kubernetesConnectionMock)
	assert.Nil(t, err)
	assert.Equal(t, res.Result, 0)
}

func Test_givenDeadDeployment_whenNumberOfNodesDeadController_thenReturnOne(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesConnectionMock := mocks.NewMockKubernetesConnection(mockController)

	kubernetesConnectionMock.EXPECT().GetDeployments(peerDeploymentQuery, 0, 10000).Return(
		&v1.DeploymentList{
			Items: []v1.Deployment{
				{
					Status: v1.DeploymentStatus{
						AvailableReplicas: 0,
					},
				},
			},
		}, nil,
	)

	res, err := controller.NumberOfNodesDeadController(kubernetesConnectionMock)
	assert.Nil(t, err)
	assert.Equal(t, res.Result, 1)
}
