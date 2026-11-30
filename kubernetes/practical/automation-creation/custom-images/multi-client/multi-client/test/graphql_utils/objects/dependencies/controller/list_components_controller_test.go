package controller

import (
	"fmt"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"testing"
)

const componentName = "peer"
const page = 0
const size = 10

func Test_givenErrorOnGetServices_whenListComponents_thenReturnError(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	kubernetesMethodsInterface := mocks.NewMockKubernetesConnection(mockController)

	componentQuery := fmt.Sprintf("type-component=%s", componentName)
	kubernetesMethodsInterface.EXPECT().GetServices(componentQuery, page, size).Return(nil, fmt.Errorf("error"))

	response, err := controller.ListComponentsController(
		componentName,
		page,
		size,
		kubernetesMethodsInterface)
	assert.Nil(t, response)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "error getting the services")
}

func Test_givenSuccessOnGetServices_whenListComponents_thenReturnExpectedResult(t *testing.T) {
	mockController := gomock.NewController(t)
	defer mockController.Finish()
	kubernetesMethodsInterface := mocks.NewMockKubernetesConnection(mockController)

	componentQuery := fmt.Sprintf("type-component=%s", componentName)
	serviceList := &v1.ServiceList{
		Items: []v1.Service{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "ip1",
				},
			},
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "ip2",
				},
			},
		},
	}
	kubernetesMethodsInterface.EXPECT().GetServices(componentQuery, page, size).Return(serviceList, nil)

	response, err := controller.ListComponentsController(
		componentName,
		page,
		size,
		kubernetesMethodsInterface)
	assert.Nil(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "ip1", response.Services[0])
	assert.Equal(t, "ip2", response.Services[1])
}
