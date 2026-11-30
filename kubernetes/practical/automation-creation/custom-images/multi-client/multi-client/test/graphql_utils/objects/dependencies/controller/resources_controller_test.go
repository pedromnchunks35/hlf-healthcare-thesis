package controller

import (
	"fmt"
	"multi-client/graphql_utils/objects/dependencies/controller"
	"multi-client/mocks"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const errorQueryingServicesMessage = "something went wrong querying the services"

func Test_givenError_whenResourcesController_thenException(t *testing.T) {
	mockController := gomock.NewController(t)

	kubernetesMock := mocks.NewMockKubernetesConnection(mockController)

	kubernetesMock.EXPECT().GetServices("", 0, 1).Return(nil, fmt.Errorf(""))

	res, err := controller.ResourcesController(0, 1, kubernetesMock)
	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), errorQueryingServicesMessage)
}

func Test_givenNoErrors_whenResourcesController_thenReturnValidResponse(t *testing.T) {
	mockController := gomock.NewController(t)

	kubernetesMock := mocks.NewMockKubernetesConnection(mockController)

	kubernetesMock.EXPECT().GetServices("", 0, 1).Return(&v1.ServiceList{
		Items: []v1.Service{
			{
				Spec: v1.ServiceSpec{
					Type: "Peer",
					Selector: map[string]string{
						"service": "peer",
					},
					ClusterIP: "1",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name: "orgx-peer1",
				},
			},
			{
				Spec: v1.ServiceSpec{
					Type: "Peer2",
					Selector: map[string]string{
						"service": "peer2",
					},
					ClusterIP: "2",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name: "orgx-peer2",
				},
			},
		},
	}, nil)

	res, err := controller.ResourcesController(0, 1, kubernetesMock)
	assert.Nil(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, len(res.Response), 2)

	firstItem := res.Response[0]
	assert.Equal(t, firstItem.IpAddress, "1")
	assert.Equal(t, firstItem.Selector, "peer")
	assert.Equal(t, firstItem.ServiceName, "orgx-peer1")
	assert.Equal(t, firstItem.ServiceType, "Peer")
}
