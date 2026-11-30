package controller

import (
	"fmt"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	v1 "k8s.io/api/core/v1"
)

const servicePeerQuery = "type-component=peer"

const errorGetingServices = "error getting the services"

func Test_givenErrorGettingServices_whenNumberOfNodesController_thenException(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesMock := mocks.NewMockKubernetesConnection(mockController)

	kubernetesMock.EXPECT().GetServices(servicePeerQuery, 0, 10000).Return(nil, fmt.Errorf(""))

	res, err := controller.NumberOfNodesController(kubernetesMock)
	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), errorGetingServices)
}

func Test_givenNoServices_whenNumberOfNodesController_thenReturnZero(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesMock := mocks.NewMockKubernetesConnection(mockController)

	kubernetesMock.EXPECT().GetServices(servicePeerQuery, 0, 10000).Return(
		&v1.ServiceList{
			Items: []v1.Service{},
		},
		nil,
	)

	res, err := controller.NumberOfNodesController(kubernetesMock)
	assert.Nil(t, err)
	assert.NotNil(t, res.Result, 0)
}

func Test_givenOneService_whenNumberOfNodesController_thenReturnOne(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()

	kubernetesMock := mocks.NewMockKubernetesConnection(mockController)

	kubernetesMock.EXPECT().GetServices(servicePeerQuery, 0, 10000).Return(
		&v1.ServiceList{
			Items: []v1.Service{
				{},
			},
		},
		nil,
	)

	res, err := controller.NumberOfNodesController(kubernetesMock)
	assert.Nil(t, err)
	assert.NotNil(t, res.Result, 1)
}
